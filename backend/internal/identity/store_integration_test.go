//go:build integration

package identity

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/authn"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database/sqlc"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/testsupport/isolated"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func fixtureID(n int) pgtype.UUID {
	id, ok := authn.ParseID(fmt.Sprintf("00000000-0000-4000-8000-%012d", n))
	if !ok {
		panic("invalid synthetic ID")
	}
	return id
}

func runtimeStore(t *testing.T, ctx context.Context, maxConns int) *Store {
	t.Helper()
	probe, err := isolated.ConnectIsolated(ctx, "runtime")
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close(ctx)
	password, err := os.ReadFile("/fixtures/runtime-password")
	if err != nil {
		t.Fatal("isolated role credential missing")
	}
	dsn := url.URL{Scheme: "postgresql", Host: "postgres-test:5432", Path: "/" + isolated.FixtureDB,
		User: url.UserPassword("reservena_runtime", string(password)), RawQuery: "sslmode=verify-full"}
	values := map[string]string{
		"DATABASE_ENABLED": "true", "DATABASE_URL": dsn.String(), "DATABASE_SSL_ROOT_CERT": "/fixtures/ca.crt",
		"DATABASE_ALLOWED_HOST": "postgres-test", "DATABASE_CONNECTION_MODE": "direct", "DATABASE_MAX_CONNS": strconv.Itoa(maxConns),
	}
	config, err := database.Load(func(k string) string { return values[k] }, "test")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := database.Open(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close(context.Background()) })
	lease, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Release()
	if err := isolated.CheckTarget(ctx, lease.Conn(), "reservena_runtime"); err != nil {
		t.Fatal(err)
	}
	return NewStore(pool)
}

func fixtureExec(t *testing.T, ctx context.Context, conn *pgx.Conn, sql string, args ...any) {
	t.Helper()
	if _, err := conn.Exec(ctx, sql, args...); err != nil {
		t.Fatal(database.Sanitize(err, "auth_fixture_failed"))
	}
}

func TestIntegrationAuthentication(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store := runtimeStore(t, ctx, 1)
	owner, staff, outsider, disabled, newUser, rolledBack := fixtureID(111), fixtureID(112), fixtureID(113), fixtureID(114), fixtureID(115), fixtureID(116)
	first, second := fixtureID(101), fixtureID(102)
	migrator, err := isolated.ConnectIsolated(ctx, "migrator")
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close(ctx)
	fixtureExec(t, ctx, migrator, "INSERT INTO reservena.users(id,display_name,status) VALUES ($1,'Fixture Owner','active'),($2,'Fixture Staff','active'),($3,'Fixture Visitor','active'),($4,'Fixture Disabled','disabled')", owner, staff, outsider, disabled)
	fixtureExec(t, ctx, migrator, "INSERT INTO reservena.businesses(id,name,slug) VALUES ($1,'Fixture Kitchen','auth-fixture-kitchen'),($2,'Fixture Catering','auth-fixture-catering')", first, second)
	fixtureExec(t, ctx, migrator, "INSERT INTO reservena.business_memberships(business_id,user_id,role,status,can_review_payments) VALUES ($1,$3,'owner','active',false),($2,$3,'owner','active',false),($2,$4,'staff','active',true),($1,$4,'staff','revoked',false),($1,$5,'staff','invited',false),($2,$6,'staff','active',false)", first, second, owner, staff, outsider, disabled)
	fixtureExec(t, ctx, migrator, "INSERT INTO reservena.platform_grants(user_id,capability) VALUES ($1,'super_admin')", owner)
	fixtureExec(t, ctx, migrator, "INSERT INTO reservena.platform_grants(user_id,capability,revoked_at) VALUES ($1,'super_admin',now())", outsider)
	t.Run("idempotent_profile_sync", func(t *testing.T) {
		if _, err := store.Profile(ctx, newUser, false); !errors.Is(err, ErrProfileMissing) {
			t.Fatal("new subject already has a profile")
		}
		for range 2 {
			p, err := store.Profile(ctx, newUser, true)
			if err != nil || p.ID != newUser.String() || p.DisplayName != "ReserveNa member" || len(p.PlatformCapabilities) != 0 {
				t.Fatalf("invalid profile synchronization: %v", err)
			}
		}
		if _, err := store.Profile(ctx, disabled, true); !errors.Is(err, ErrForbidden) {
			t.Fatal("disabled profile reactivated")
		}
	})
	t.Run("memberships_and_platform_permissions", func(t *testing.T) {
		list, err := store.Memberships(ctx, owner)
		if err != nil || len(list) != 2 {
			t.Fatal("multi-business owner lost scoped access")
		}
		g, err := store.Profile(ctx, owner, false)
		if err != nil || !slices.Equal(g.PlatformCapabilities, []string{"super_admin"}) {
			t.Fatal("explicit grant omitted")
		}
		g, err = store.Profile(ctx, outsider, false)
		if err != nil || len(g.PlatformCapabilities) != 0 {
			t.Fatal("revoked grant exposed")
		}
		for _, tc := range []struct {
			name           string
			user, business pgtype.UUID
			permission     string
		}{
			{"owner", owner, first, ManageBusiness},
			{"staff_review", staff, second, ReviewPayments},
			{"revoked", staff, first, ""},
			{"invited", outsider, first, ""},
			{"missing", outsider, second, ""},
			{"disabled", disabled, second, ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got, err := store.Membership(ctx, tc.user, tc.business)
				if tc.permission == "" {
					if !errors.Is(err, ErrForbidden) {
						t.Fatal("unauthorized business lookup succeeded")
					}
				} else if err != nil || got.BusinessID != tc.business.String() || !slices.Contains(got.Permissions, tc.permission) {
					t.Fatal("authorized membership did not resolve")
				}
			})
		}
	})
	t.Run("restricted_runtime_sql", func(t *testing.T) {
		for _, tc := range []struct {
			name, statement string
			args            []any
		}{
			{"foreign_user_insert", "INSERT INTO reservena.users(id,display_name) VALUES ($1,'ReserveNa member')", []any{fixtureID(171)}},
			{"arbitrary_profile_attributes", "INSERT INTO reservena.users(id,display_name) VALUES ($1,'Foreign profile name')", []any{fixtureID(170)}},
			{"create_platform_grant", "INSERT INTO reservena.platform_grants(user_id,capability) VALUES ($1,'super_admin')", []any{staff}},
			{"mutate_membership", "UPDATE reservena.business_memberships SET role='owner' WHERE user_id=$1", []any{staff}},
			{"create_membership", "INSERT INTO reservena.business_memberships(business_id,user_id,role) VALUES ($1,$2,'owner')", []any{first, staff}},
			{"update_profile", "UPDATE reservena.users SET status='active' WHERE id=$1", []any{disabled}},
			{"read_bearer_digests", "SELECT token_hash FROM reservena.guest_tracking_tokens", nil},
			{"runtime_ddl", "CREATE TABLE reservena.unauthorized(id int)", nil},
			{"assume_migrator", "SET ROLE reservena_migrator", nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				err := store.withSubject(ctx, fixtureID(170), pgx.ReadWrite, func(ctx context.Context, tx pgx.Tx, _ *sqlc.Queries) error {
					_, err := tx.Exec(ctx, tc.statement, tc.args...)
					return err
				})
				var pgErr *pgconn.PgError
				if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
					t.Fatal("expected insufficient privilege")
				}
			})
		}
	})
	t.Run("pooled_context_and_rollback", func(t *testing.T) {
		injected := errors.New("rollback probe")
		var pid uint32
		err := store.withSubject(ctx, rolledBack, pgx.ReadWrite, func(ctx context.Context, tx pgx.Tx, q *sqlc.Queries) error {
			pid = tx.Conn().PgConn().PID()
			if err := q.CreateAuthProfile(ctx, rolledBack); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "SELECT set_config('reservena.business_id',$1,true)", second.String())
			if err != nil {
				return err
			}
			return injected
		})
		if !errors.Is(err, injected) {
			t.Fatal("rollback probe failed")
		}
		if _, err := store.Profile(ctx, rolledBack, false); !errors.Is(err, ErrProfileMissing) {
			t.Fatal("rolled-back profile persisted")
		}
		var wg sync.WaitGroup
		concurrent := fixtureID(117)
		parallel := runtimeStore(t, ctx, 4)
		for i := range 16 {
			wg.Go(func() {
				if i%2 == 0 {
					p, err := parallel.Profile(ctx, concurrent, true)
					if err != nil || p.ID != concurrent.String() || len(p.PlatformCapabilities) != 0 {
						t.Error("concurrent sync failed")
					}
				} else {
					user, business := staff, second
					if i%4 == 3 {
						user, business = owner, first
					}
					got, err := store.Membership(ctx, user, business)
					if err != nil || got.BusinessID != business.String() {
						t.Error("pooled authorization crossed tenants")
					}
				}
			})
		}
		wg.Wait()
		lease, err := store.pool.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer lease.Release()
		var user, tenant string
		var readOnly bool
		err = lease.QueryRow(ctx, "SELECT coalesce(current_setting('reservena.user_id',true),''),coalesce(current_setting('reservena.business_id',true),''),current_setting('transaction_read_only')='on'").Scan(&user, &tenant, &readOnly)
		if err != nil || lease.Conn().PgConn().PID() != pid || user != "" || tenant != "" || !readOnly {
			t.Fatal("transaction settings leaked or original connection was not reused")
		}
		tx, err := lease.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, "SELECT set_config('reservena.user_id',$1,true),set_config('reservena.business_id',$2,true)", staff.String(), first.String()); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM reservena.businesses").Scan(&count); err != nil || count != 0 {
			t.Fatal("tenant GUC alone was accepted")
		}
	})
	t.Run("http_security_boundary", func(t *testing.T) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		encode := base64.RawURLEncoding.EncodeToString
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
				"kid": "fixture", "alg": "ES256", "kty": "EC", "crv": "P-256",
				"x": encode(key.X.FillBytes(make([]byte, 32))), "y": encode(key.Y.FillBytes(make([]byte, 32))),
			}}})
		}))
		defer server.Close()
		iss := server.URL + "/auth/v1"
		h := Routes(authn.NewVerifier(authn.Config{Issuer: iss, JWKS: server.URL, Algorithm: "ES256", Timeout: time.Second, CacheTTL: time.Minute}), store)
		now := time.Now()
		raw := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
			"iss": iss, "sub": staff.String(), "role": "authenticated", "aud": "authenticated", "iat": now.Unix(),
			"exp": now.Add(time.Minute).Unix(), "session_id": fixtureID(172).String(),
			"user_metadata": map[string]string{"role": "super_admin"},
		})
		raw.Header["kid"] = "fixture"
		signed, err := raw.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name, method, path, body string
			auth                     []string
			status                   int
		}{
			{"missing", "GET", "/me", "", nil, 401},
			{"malformed", "GET", "/me", "", []string{"Bearer invalid-token"}, 401},
			{"multiple", "GET", "/me", "", []string{"Bearer " + signed, "Bearer " + signed}, 401},
			{"valid", "GET", "/me", "", []string{"Bearer " + signed}, 200},
			{"verified_scope", "GET", "/memberships/" + second.String(), "", []string{"Bearer " + signed}, 200},
			{"cross_tenant", "GET", "/memberships/" + first.String(), "", []string{"Bearer " + signed}, 403},
			{"client_roles", "POST", "/profile/sync", "{\"role\":\"super_admin\"}", []string{"Bearer " + signed}, 400},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				for _, value := range tc.auth {
					req.Header.Add("Authorization", value)
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != tc.status || rec.Header().Get("Cache-Control") != "no-store" {
					t.Fatalf("expected %d no-store, got %d", tc.status, rec.Code)
				}
				if tc.name == "valid" && (!strings.Contains(rec.Body.String(), staff.String()) || strings.Contains(rec.Body.String(), "super_admin")) {
					t.Fatal("HTTP trusted client metadata or returned wrong subject")
				}
			})
		}
	})
}
