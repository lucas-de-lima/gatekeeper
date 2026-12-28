// Package repository provides PostgreSQL repository implementations backed by sqlc.
package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
)

// UserRepository implements user persistence using sqlc-generated queries.
type UserRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// NewUserRepository constructs a UserRepository wrapping sqlc Queries.
func NewUserRepository(queries *db.Queries) *UserRepository {
	return &UserRepository{queries: queries}
}

// WithPool attaches a pgxpool.Pool for transactional multi-table writes.
func (r *UserRepository) WithPool(pool *pgxpool.Pool) *UserRepository {
	r.pool = pool
	return r
}

// Create inserts a new identity and tenant membership inside a transaction when a pool is configured.
// PostgreSQL unique violations (23505) are mapped to entity.ErrConflict.
func (r *UserRepository) Create(ctx context.Context, user *entity.User) (*entity.User, error) {
	q := r.queries
	var tx pgx.Tx
	if r.pool != nil {
		var err error
		tx, err = r.pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer func() {
			_ = tx.Rollback(ctx)
		}()
		q = r.queries.WithTx(tx)
	}

	identity, err := q.CreateIdentity(ctx, db.CreateIdentityParams{
		ID:           user.ID,
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, entity.ErrConflict
		}
		return nil, err
	}

	membershipID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	membership, err := q.CreateMembership(ctx, db.CreateMembershipParams{
		ID:         membershipID,
		IdentityID: identity.ID,
		TenantID:   user.TenantID,
		Role:       user.Role,
		Active:     user.Active,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, entity.ErrConflict
		}
		return nil, err
	}

	if tx != nil {
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
	}

	return &entity.User{
		ID:        identity.ID,
		TenantID:  membership.TenantID,
		Name:      identity.Name,
		Email:     identity.Email,
		Role:      membership.Role,
		Active:    membership.Active,
		CreatedAt: identity.CreatedAt,
		UpdatedAt: identity.UpdatedAt,
	}, nil
}

// ListByTenant returns all non-deleted users belonging to the given tenant.
func (r *UserRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]entity.User, error) {
	rows, err := r.queries.ListUsersByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	users := make([]entity.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, entity.User{
			ID:        row.ID,
			TenantID:  row.TenantID,
			Name:      row.Name,
			Email:     row.Email,
			Role:      row.Role,
			Active:    row.Active,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return users, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// FindByEmail retrieves a non-deleted user by email, mapping pgx.ErrNoRows to entity.ErrNotFound.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}

	return &entity.User{
		ID:           row.ID,
		TenantID:     row.TenantID,
		TenantStatus: row.TenantStatus,
		Name:         row.Name,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		Role:         row.Role,
		Active:       row.Active,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}, nil
}
