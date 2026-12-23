//go:build integration

package database_test

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database/sqlc"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/testsupport/isolated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

//go:embed testdata/schema.sql
var schemaFixture string

func fixtureID(n int) pgtype.UUID {
	var id pgtype.UUID
	if err := id.Scan(fmt.Sprintf("00000000-0000-4000-8000-%012d", n)); err != nil {
		panic("invalid synthetic fixture ID")
	}
	return id
}

func isolatedConn(t *testing.T, ctx context.Context, role string) *pgx.Conn {
	t.Helper()
	conn, err := isolated.ConnectIsolated(ctx, role)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

func sqlState(err error) string {
	if err == nil {
		return "success"
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return "non-SQL error"
}

func execSchema(t *testing.T, ctx context.Context, db sqlc.DBTX, statement string, args ...any) {
	t.Helper()
	if _, err := db.Exec(ctx, statement, args...); err != nil {
		t.Fatalf("fixture statement failed (%s)", sqlState(err))
	}
}

func requireState(t *testing.T, want string, err error) {
	t.Helper()
	if got := sqlState(err); got != want {
		t.Fatalf("expected SQLSTATE %s, got %s", want, got)
	}
}

func TestIntegrationSchema(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	migrator := isolatedConn(t, ctx, "migrator")
	seed, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal("could not begin fixture transaction")
	}
	defer seed.Rollback(ctx)
	execSchema(t, ctx, seed, schemaFixture)
	if err := seed.Commit(ctx); err != nil {
		t.Fatalf("could not commit fixture (%s)", sqlState(err))
	}
	t.Run("objects_after_reapplication", func(t *testing.T) {
		var owned, indexed int
		err := migrator.QueryRow(ctx, `SELECT count(*) FROM pg_catalog.pg_class c
		  JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
		  WHERE n.nspname='reservena' AND c.relkind='r' AND c.relrowsecurity
		    AND pg_catalog.pg_get_userbyid(c.relowner)=current_user`).Scan(&owned)
		if err != nil || owned != 19 {
			t.Fatalf("expected 19 migrator-owned tables with RLS, got %d", owned)
		}
		err = migrator.QueryRow(ctx, `SELECT count(*) FROM pg_catalog.pg_indexes
		  WHERE schemaname='reservena' AND indexname IN
		    ('businesses_slug_key','business_memberships_user_idx','offerings_active_idx','capacity_buckets_date_idx',
		     'capacity_buckets_daily_idx','reservations_status_date_idx','reservations_expiring_idx','customers_email_idx',
		     'payments_pending_idx','business_subscriptions_lookup_idx','audit_events_tenant_time_idx','idempotency_records_expiry_idx')`).Scan(&indexed)
		if err != nil || indexed != 12 {
			t.Fatalf("expected 12 representative lookup indexes, got %d", indexed)
		}
	})
	t.Run("constraints", func(t *testing.T) { testSchemaConstraints(t, ctx, migrator) })
	t.Run("generated_queries_and_historical_prices", func(t *testing.T) { testGeneratedQueries(t, ctx, migrator) })
	t.Run("distinct_roles_and_tenant_reads", func(t *testing.T) { testSchemaRoles(t, ctx, migrator) })
	t.Run("concurrent_capacity_and_rollback", func(t *testing.T) { testCapacity(t, ctx, migrator) })
}

func testSchemaConstraints(t *testing.T, ctx context.Context, db *pgx.Conn) {
	a, b := fixtureID(1), fixtureID(2)
	owner := fixtureID(11)
	r, bucket, offering, payment := fixtureID(61), fixtureID(41), fixtureID(31), fixtureID(71)
	for _, tc := range []struct {
		name, state, statement string
		args                   []any
	}{
		{"duplicate_slug", "23505", "INSERT INTO reservena.businesses (name,slug) VALUES ('Duplicate','sample-kitchen')", nil},
		{"unverified_public_business", "23514", "UPDATE reservena.businesses SET status='active' WHERE id=$1", []any{b}},
		{"duplicate_membership", "23505", "INSERT INTO reservena.business_memberships (business_id,user_id,role) VALUES ($1,$2,'owner')", []any{a, owner}},
		{"invalid_membership_role", "23514", "UPDATE reservena.business_memberships SET role='admin' WHERE business_id=$1", []any{a}},
		{"invalid_role_combination", "23514", "UPDATE reservena.business_memberships SET can_review_payments=true WHERE business_id=$1 AND user_id=$2", []any{a, owner}},
		{"foreign_offering_pool", "23503", "UPDATE reservena.offerings SET pool_id=$3 WHERE business_id=$1 AND id=$2", []any{a, offering, fixtureID(22)}},
		{"foreign_offering", "23503", "UPDATE reservena.reservations SET offering_id=$3 WHERE business_id=$1 AND id=$2", []any{a, r, fixtureID(32)}},
		{"foreign_customer", "23503", "UPDATE reservena.reservations SET customer_id=$3 WHERE business_id=$1 AND id=$2", []any{a, r, fixtureID(52)}},
		{"foreign_bucket", "23503", "UPDATE reservena.reservations SET primary_bucket_id=$3 WHERE business_id=$1 AND id=$2", []any{a, r, fixtureID(42)}},
		{"foreign_allocation_bucket", "23503", "UPDATE reservena.reservation_allocations SET bucket_id=$3 WHERE business_id=$1 AND reservation_id=$2", []any{a, r, fixtureID(42)}},
		{"foreign_payment_reservation", "23503", "UPDATE reservena.payments SET reservation_id=$3 WHERE business_id=$1 AND id=$2", []any{a, payment, fixtureID(62)}},
		{"foreign_proof_payment", "23503", "UPDATE reservena.payment_proofs SET payment_id=$2 WHERE business_id=$1", []any{a, fixtureID(72)}},
		{"foreign_guest_token_reservation", "23503", "UPDATE reservena.guest_tracking_tokens SET reservation_id=$2 WHERE business_id=$1", []any{a, fixtureID(62)}},
		{"foreign_idempotency_result", "23503", "UPDATE reservena.idempotency_records SET reservation_id=$2 WHERE business_id=$1", []any{a, fixtureID(62)}},
		{"negative_price", "23514", "UPDATE reservena.offerings SET price_centavos=-1 WHERE business_id=$1 AND id=$2", []any{a, offering}},
		{"negative_deposit", "23514", "UPDATE reservena.reservations SET deposit_centavos=-1 WHERE business_id=$1 AND id=$2", []any{a, r}},
		{"invalid_deposit_configuration", "23514", "UPDATE reservena.offerings SET deposit_basis_points=500 WHERE business_id=$1 AND id=$2", []any{a, offering}},
		{"invalid_payment_amount", "23514", "UPDATE reservena.payments SET amount_centavos=-1 WHERE business_id=$1 AND id=$2", []any{a, payment}},
		{"negative_capacity", "23514", "UPDATE reservena.capacity_buckets SET capacity=-1 WHERE business_id=$1 AND id=$2", []any{a, bucket}},
		{"capacity_counter_overflow", "23514", "UPDATE reservena.capacity_buckets SET allocated_units=capacity+1 WHERE business_id=$1 AND id=$2", []any{a, bucket}},
		{"invalid_slot_range", "23514", "UPDATE reservena.capacity_buckets SET ends_at=starts_at WHERE business_id=$1 AND id=$2", []any{a, bucket}},
		{"invalid_local_hours", "23514", "UPDATE reservena.availability_rules SET closes_at=opens_at WHERE business_id=$1", []any{a}},
		{"duplicate_slot_start", "23505", `INSERT INTO reservena.capacity_buckets (business_id,pool_id,mode,service_date,starts_at,ends_at,capacity)
		  SELECT business_id,pool_id,mode,service_date,starts_at,ends_at,capacity FROM reservena.capacity_buckets WHERE business_id=$1 AND id=$2`, []any{a, bucket}},
		{"duplicate_daily_date", "23505", `INSERT INTO reservena.capacity_buckets (business_id,pool_id,mode,service_date,starts_at,ends_at,capacity)
		  SELECT business_id,pool_id,mode,service_date,starts_at+interval '1 hour',ends_at,capacity FROM reservena.capacity_buckets WHERE business_id=$1 AND id=$2`, []any{b, fixtureID(42)}},
		{"invalid_reservation_quantity", "23514", "UPDATE reservena.reservations SET quantity=0,total_centavos=0,deposit_centavos=0 WHERE business_id=$1 AND id=$2", []any{a, r}},
		{"invalid_total_snapshot", "23514", "UPDATE reservena.reservations SET total_centavos=99999 WHERE business_id=$1 AND id=$2", []any{a, r}},
		{"invalid_hold", "23514", "UPDATE reservena.reservations SET hold_expires_at=created_at WHERE business_id=$1 AND id=$2", []any{a, r}},
		{"duplicate_reference", "23505", "UPDATE reservena.reservations SET reference='SAMPLE02' WHERE business_id=$1 AND id=$2", []any{a, r}},
		{"duplicate_booking_intent", "23505", `INSERT INTO reservena.reservations (business_id,customer_id,offering_id,pool_id,primary_bucket_id,
		  booking_intent_id,reference,service_date,starts_at,ends_at,timezone,quantity,unit_price_centavos,total_centavos,deposit_centavos,status)
		  SELECT business_id,customer_id,offering_id,pool_id,primary_bucket_id,booking_intent_id,'SAMPLE03',service_date,starts_at,ends_at,timezone,
		  quantity,unit_price_centavos,total_centavos,deposit_centavos,'confirmed' FROM reservena.reservations WHERE business_id=$1 AND id=$2`, []any{a, r}},
		{"invalid_review_metadata", "23514", "UPDATE reservena.payments SET status='verified' WHERE business_id=$1 AND id=$2", []any{a, payment}},
		{"foreign_reviewer", "23503", `UPDATE reservena.payments SET status='rejected',reviewed_at=created_at,reviewer_id=$2,rejection_reason='Unreadable'
		  WHERE business_id=$1`, []any{b, fixtureID(12)}},
		{"proof_public_url", "23514", "UPDATE reservena.payment_proofs SET object_key='https://example.invalid/proof.png' WHERE business_id=$1", []any{a}},
		{"short_tracking_hash", "23514", "UPDATE reservena.guest_tracking_tokens SET token_hash=decode('ab','hex') WHERE business_id=$1", []any{a}},
		{"duplicate_idempotency_key", "23505", "INSERT INTO reservena.idempotency_records SELECT * FROM reservena.idempotency_records WHERE business_id=$1", []any{a}},
		{"restrict_financial_history_deletion", "23503", "DELETE FROM reservena.reservations WHERE business_id=$1 AND id=$2", []any{a, r}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := db.Begin(ctx)
			if err != nil {
				t.Fatal("could not begin constraint test")
			}
			defer tx.Rollback(ctx)
			_, err = tx.Exec(ctx, tc.statement, tc.args...)
			requireState(t, tc.state, err)
		})
	}
}

func testGeneratedQueries(t *testing.T, ctx context.Context, migrator *pgx.Conn) {
	c, _ := fixture(t)
	p := open(t, c)
	lease, err := p.Acquire(ctx)
	if err != nil {
		t.Fatal("could not acquire existing pgxpool connection")
	}
	defer lease.Release()
	public, err := sqlc.New(lease).GetPublicBusinessBySlug(ctx, "sample-kitchen")
	if err != nil || public.ID != fixtureID(1) {
		t.Fatal("generated public lookup via existing pgxpool failed")
	}
	tx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal("could not begin price history test")
	}
	defer tx.Rollback(ctx)
	q := sqlc.New(migrator).WithTx(tx)
	a, r, o := fixtureID(1), fixtureID(61), fixtureID(31)
	execSchema(t, ctx, tx, "UPDATE reservena.offerings SET price_centavos=60000 WHERE business_id=$1 AND id=$2", a, o)
	offering, err := q.GetOffering(ctx, sqlc.GetOfferingParams{BusinessID: a, ID: o})
	if err != nil || offering.PriceCentavos != 60000 {
		t.Fatal("generated catalog lookup did not return the updated price")
	}
	res, err := q.GetReservation(ctx, sqlc.GetReservationParams{BusinessID: a, ID: r})
	if err != nil || res.UnitPriceCentavos != 50000 || res.TotalCentavos != 100000 || res.DepositCentavos != 20000 || res.Status != "pending_verification" {
		t.Fatal("generated reservation lookup did not preserve the price and status snapshots")
	}
	var status string
	err = tx.QueryRow(ctx, "SELECT status FROM reservena.payments WHERE business_id=$1 AND reservation_id=$2", a, r).Scan(&status)
	if err != nil || status != "submitted" {
		t.Fatal("payment did not have its independent submitted status")
	}
	execSchema(t, ctx, tx, `UPDATE reservena.payments SET status='verified',reviewer_id=$3,reviewed_at='2040-12-22 18:00Z'
	  WHERE business_id=$1 AND reservation_id=$2`, a, r, fixtureID(12))
	res, err = q.GetReservation(ctx, sqlc.GetReservationParams{BusinessID: a, ID: r})
	if err != nil || res.Status != "pending_verification" {
		t.Fatal("payment review unexpectedly changed the reservation lifecycle")
	}
}

func testSchemaRoles(t *testing.T, ctx context.Context, migrator *pgx.Conn) {
	runtime := isolatedConn(t, ctx, "runtime")
	diagnostic := isolatedConn(t, ctx, "diagnostic")
	a, b := fixtureID(1), fixtureID(2)
	t.Run("migrator_permissions_and_defaults", func(t *testing.T) {
		tx, err := migrator.Begin(ctx)
		if err != nil {
			t.Fatal("could not begin migrator ACL test")
		}
		defer tx.Rollback(ctx)
		execSchema(t, ctx, tx, "CREATE TABLE reservena.fixture_acl(id integer PRIMARY KEY)")
		var defaultsClosed bool
		err = tx.QueryRow(ctx, `SELECT NOT has_table_privilege('reservena_runtime','reservena.fixture_acl','SELECT')
		  AND NOT has_table_privilege('reservena_diagnostic','reservena.fixture_acl','SELECT')
		  AND NOT has_function_privilege('reservena_runtime','reservena.touch_updated_at()','EXECUTE')
		  AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname=current_user
		    AND (rolsuper OR rolcreaterole OR rolcreatedb OR rolbypassrls))`).Scan(&defaultsClosed)
		if err != nil || !defaultsClosed {
			t.Fatal("migration ownership or default application grants were too broad")
		}
	})
	t.Run("runtime_acl", func(t *testing.T) {
		var restricted bool
		err := runtime.QueryRow(ctx, `SELECT current_setting('transaction_read_only')='on'
		  AND NOT pg_has_role(current_user,'reservena_migrator','MEMBER')
		  AND NOT has_database_privilege(current_user,current_database(),'CREATE,TEMP')
		  AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname=current_user
		    AND (rolsuper OR rolcreaterole OR rolcreatedb OR rolbypassrls))`).Scan(&restricted)
		if err != nil || !restricted {
			t.Fatal("runtime role can manage database objects, bypass RLS or inherit migration privileges")
		}
		for _, tc := range []struct{ name, statement string }{
			{"create_application_table", "CREATE TABLE reservena.unauthorized(id integer)"},
			{"create_public_table", "CREATE TABLE public.unauthorized(id integer)"},
			{"modify_table", "ALTER TABLE reservena.businesses ADD COLUMN unauthorized integer"},
			{"escalate_role", "ALTER ROLE reservena_runtime SUPERUSER"},
			{"assume_migrator", "SET ROLE reservena_migrator"},
			{"read_private_schema", "SELECT * FROM fixture_private.sentinel"},
			{"read_migration_schema", "SELECT * FROM reservena_migrations.goose_db_version"},
			{"mutate_capacity", "UPDATE reservena.capacity_buckets SET allocated_units=0"},
			{"delete_audit", "DELETE FROM reservena.audit_events"},
			{"read_token_digests", "SELECT token_hash FROM reservena.guest_tracking_tokens"},
			{"read_idempotency_digests", "SELECT key_hash FROM reservena.idempotency_records"},
			{"read_grant_internal_columns", "SELECT revoked_at FROM reservena.platform_grants"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				// Read-write mode distinguishes privilege denial from a read-only transaction error.
				tx, err := runtime.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadWrite})
				if err != nil {
					t.Fatal("could not begin runtime ACL probe")
				}
				defer tx.Rollback(ctx)
				_, err = tx.Exec(ctx, tc.statement)
				requireState(t, "42501", err)
			})
		}
	})
	t.Run("runtime_tenant_context", func(t *testing.T) {
		q := sqlc.New(runtime)
		found, err := q.GetPublicBusinessBySlug(ctx, "sample-kitchen")
		if err != nil || found.ID != a {
			t.Fatal("public projection should expose verified active businesses")
		}
		if _, err := q.GetPublicBusinessBySlug(ctx, "sample-catering"); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("public projection exposed a draft business")
		}
		_, err = runtime.Exec(ctx, "SELECT contact_email FROM reservena.public_businesses")
		requireState(t, "42703", err)
		params := sqlc.GetBusinessMembershipParams{BusinessID: a, UserID: fixtureID(12)}
		if _, err := q.GetBusinessMembership(ctx, params); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("unscoped runtime connection exposed a membership")
		}
		tx, err := runtime.Begin(ctx)
		if err != nil {
			t.Fatal("could not begin tenant-scoped transaction")
		}
		defer tx.Rollback(ctx)
		execSchema(t, ctx, tx, "SELECT set_config('reservena.user_id',$1,true), set_config('reservena.business_id',$2,true)", fixtureID(12).String(), a.String())
		scoped := q.WithTx(tx)
		member, err := scoped.GetBusinessMembership(ctx, params)
		if err != nil || member.Role != "staff" || !member.CanReviewPayments {
			t.Fatal("generated query did not return the scoped membership")
		}
		_, err = scoped.GetOffering(ctx, sqlc.GetOfferingParams{BusinessID: b, ID: fixtureID(32)})
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("generated query escaped the runtime tenant context")
		}
		var own, foreign int
		err = tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE business_id=$1),count(*) FILTER (WHERE business_id<>$1)
		  FROM reservena.reservations`, a).Scan(&own, &foreign)
		if err != nil || own != 1 || foreign != 0 {
			t.Fatal("RLS did not restrict an unfiltered tenant-table read")
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal("could not close tenant scope")
		}
		if _, err := q.GetBusinessMembership(ctx, params); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("tenant selector survived the transaction on the same connection")
		}
	})
	t.Run("diagnostic_only", func(t *testing.T) {
		var one int
		if err := diagnostic.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
			t.Fatal("diagnostic identity failed its connectivity query")
		}
		_, err := diagnostic.Exec(ctx, "SELECT * FROM reservena.public_businesses")
		requireState(t, "42501", err)
	})
}

func testCapacity(t *testing.T, ctx context.Context, migrator *pgx.Conn) {
	bucketA := sqlc.GetCapacityBucketParams{BusinessID: fixtureID(1), ID: fixtureID(41)}
	bucketB := sqlc.GetCapacityBucketParams{BusinessID: fixtureID(2), ID: fixtureID(42)}
	q := sqlc.New(migrator)
	allocateA := sqlc.TryAllocateCapacityParams{BusinessID: bucketA.BusinessID, ID: bucketA.ID, Units: 1}
	tx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal("could not begin the rollback probe")
	}
	defer tx.Rollback(ctx)
	inside, err := q.WithTx(tx).TryAllocateCapacity(ctx, allocateA)
	if err != nil || inside != 1 {
		t.Fatal("generated capacity update did not reserve one unit inside the transaction")
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal("capacity rollback failed")
	}
	bucket, err := q.GetCapacityBucket(ctx, bucketA)
	if err != nil || bucket.AllocatedUnits != 0 {
		t.Fatal("rolled back allocation still consumed capacity")
	}
	zero := allocateA
	zero.Units = 0
	if _, err := q.TryAllocateCapacity(ctx, zero); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("invalid allocation amount was accepted")
	}

	const attempts = 16
	start := make(chan struct{})
	ready := make(chan struct{}, attempts)
	results := make(chan error, attempts)
	for range attempts {
		go func() {
			conn, err := isolated.ConnectIsolated(ctx, "migrator")
			ready <- struct{}{}
			if err != nil {
				results <- err
				return
			}
			defer conn.Close(context.Background())
			<-start
			tx, err := conn.Begin(ctx)
			if err != nil {
				results <- err
				return
			}
			defer tx.Rollback(ctx)
			_, err = sqlc.New(tx).TryAllocateCapacity(ctx, allocateA)
			if err == nil {
				err = tx.Commit(ctx)
			}
			results <- err
		}()
	}
	for range attempts {
		<-ready
	}
	close(start)
	succeeded, full, unexpected := 0, 0, 0
	for range attempts {
		err := <-results
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, pgx.ErrNoRows):
			full++
		default:
			unexpected++
			t.Errorf("unexpected allocation error (%s)", sqlState(err))
		}
	}
	if succeeded != 5 || full != 11 || unexpected != 0 {
		t.Fatalf("expected 5 allocations and 11 denials, got %d allocations, %d denials and %d other errors", succeeded, full, unexpected)
	}
	bucket, err = q.GetCapacityBucket(ctx, bucketA)
	if err != nil || bucket.Capacity != 5 || bucket.AllocatedUnits != bucket.Capacity {
		t.Fatal("final tenant A capacity did not match successful allocations")
	}
	bucket, err = q.GetCapacityBucket(ctx, bucketB)
	if err != nil || bucket.Capacity != 7 || bucket.AllocatedUnits != 0 {
		t.Fatal("tenant A allocations affected tenant B")
	}
	got, err := q.TryAllocateCapacity(ctx, sqlc.TryAllocateCapacityParams{BusinessID: bucketB.BusinessID, ID: bucketB.ID, Units: 1})
	if err != nil || got != 1 {
		t.Fatal("tenant B could not allocate independently")
	}
	t.Logf("%d attempts: %d committed, %d denied at capacity; rollback restored the counter and tenant B remained independent", attempts, succeeded, full)
}
