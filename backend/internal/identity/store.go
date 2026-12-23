package identity

import (
	"context"
	"errors"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrForbidden      = errors.New("access denied")
	ErrProfileMissing = errors.New("application profile missing")
)

type Profile struct {
	ID                   string   `json:"id"`
	DisplayName          string   `json:"display_name"`
	PlatformCapabilities []string `json:"platform_capabilities"`
}

type Membership struct {
	BusinessID   string   `json:"business_id"`
	BusinessName string   `json:"business_name"`
	Role         string   `json:"role"`
	Permissions  []string `json:"permissions"`
}

const (
	ViewBusiness   = "business:read"
	ManageBusiness = "business:manage"
	ReviewPayments = "payments:review"
)

func policy(role string, review bool) []string {
	switch role {
	case "owner":
		return []string{ViewBusiness, ManageBusiness, ReviewPayments}
	case "staff":
		permissions := []string{ViewBusiness}
		if review {
			permissions = append(permissions, ReviewPayments)
		}
		return permissions
	default:
		return nil
	}
}

type Store struct{ pool *database.Pool }

func NewStore(pool *database.Pool) *Store { return &Store{pool: pool} }

func (s *Store) withSubject(ctx context.Context, subject pgtype.UUID, mode pgx.TxAccessMode,
	fn func(context.Context, pgx.Tx, *sqlc.Queries) error) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: mode})
	if err != nil {
		return database.Sanitize(err, "transaction_failed")
	}
	// Rollback must also run if the request context was cancelled.
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if _, err := tx.Exec(ctx, "SELECT set_config('reservena.user_id',$1,true)", subject.String()); err != nil {
		return database.Sanitize(err, "scope_failed")
	}
	if err := fn(ctx, tx, sqlc.New(tx)); err != nil {
		return err
	}
	return database.Sanitize(tx.Commit(ctx), "commit_failed")
}

func (s *Store) Profile(ctx context.Context, subject pgtype.UUID, sync bool) (Profile, error) {
	mode := pgx.ReadOnly
	if sync {
		mode = pgx.ReadWrite
	}
	var result Profile
	err := s.withSubject(ctx, subject, mode, func(ctx context.Context, _ pgx.Tx, q *sqlc.Queries) error {
		if sync {
			if err := q.CreateAuthProfile(ctx, subject); err != nil {
				return database.Sanitize(err, "profile_sync_failed")
			}
		}
		row, err := activeProfile(ctx, q, subject)
		if err != nil {
			return err
		}
		// Capabilities are assigned explicitly by an operator, independent of membership.
		caps, err := q.ListPlatformCapabilities(ctx, subject)
		if err != nil {
			return database.Sanitize(err, "capability_lookup_failed")
		}
		result = Profile{ID: row.ID.String(), DisplayName: row.DisplayName, PlatformCapabilities: append([]string{}, caps...)}
		return nil
	})
	return result, err
}

func activeProfile(ctx context.Context, q *sqlc.Queries, subject pgtype.UUID) (sqlc.GetAuthProfileRow, error) {
	row, err := q.GetAuthProfile(ctx, subject)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return row, ErrProfileMissing
	case err != nil:
		return row, database.Sanitize(err, "profile_lookup_failed")
	case row.Status != "active":
		return row, ErrForbidden
	}
	return row, nil
}

func (s *Store) Memberships(ctx context.Context, subject pgtype.UUID) ([]Membership, error) {
	result := []Membership{}
	err := s.withSubject(ctx, subject, pgx.ReadOnly, func(ctx context.Context, _ pgx.Tx, q *sqlc.Queries) error {
		if _, err := activeProfile(ctx, q, subject); err != nil {
			return err
		}
		rows, err := q.ListAuthMemberships(ctx, subject)
		if err != nil {
			return database.Sanitize(err, "membership_lookup_failed")
		}
		for _, row := range rows {
			permissions := policy(row.Role, row.CanReviewPayments)
			if len(permissions) != 0 {
				result = append(result, Membership{row.BusinessID.String(), row.BusinessName, row.Role, permissions})
			}
		}
		return nil
	})
	return result, err
}

func (s *Store) Membership(ctx context.Context, subject, business pgtype.UUID) (Membership, error) {
	var result Membership
	err := s.withSubject(ctx, subject, pgx.ReadOnly, func(ctx context.Context, tx pgx.Tx, q *sqlc.Queries) error {
		if _, err := activeProfile(ctx, q, subject); err != nil {
			return err
		}
		row, err := q.GetAuthMembership(ctx, sqlc.GetAuthMembershipParams{UserID: subject, BusinessID: business})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}
		if err != nil {
			return database.Sanitize(err, "membership_lookup_failed")
		}
		if len(policy(row.Role, row.CanReviewPayments)) == 0 {
			return ErrForbidden
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('reservena.business_id',$1,true)", business.String()); err != nil {
			return database.Sanitize(err, "scope_failed")
		}
		// Recheck through the scoped table policy before serving protected data.
		member, err := q.GetBusinessMembership(ctx, sqlc.GetBusinessMembershipParams{BusinessID: business, UserID: subject})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}
		if err != nil {
			return database.Sanitize(err, "membership_lookup_failed")
		}
		permissions := policy(member.Role, member.CanReviewPayments)
		if member.Status != "active" || len(permissions) == 0 {
			return ErrForbidden
		}
		result = Membership{member.BusinessID.String(), row.BusinessName, member.Role, permissions}
		return nil
	})
	return result, err
}
