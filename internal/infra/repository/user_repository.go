// Package repository provides PostgreSQL repository implementations backed by sqlc.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/repository/db"
)

// UserRepository implements user persistence using sqlc-generated queries.
type UserRepository struct {
	queries *db.Queries
}

// NewUserRepository constructs a UserRepository wrapping sqlc Queries.
func NewUserRepository(queries *db.Queries) *UserRepository {
	return &UserRepository{queries: queries}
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
