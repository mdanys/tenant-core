package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/acme/tenantcore/internal/domain"
)

type UserMySQLRepository struct {
	baseRepo
}

func NewUserMySQLRepository(db *sql.DB) *UserMySQLRepository {
	return &UserMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *UserMySQLRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `
		INSERT INTO users (id, email, full_name, password_hash, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		user.ID,
		user.Email,
		user.FullName,
		user.PasswordHash,
		user.Status,
		user.CreatedAt,
		user.UpdatedAt,
	)
	return err
}

func (r *UserMySQLRepository) UpdateLastLogin(ctx context.Context, userID string, loggedInAt time.Time) error {
	const query = `
		UPDATE users
		SET last_login_at = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := r.querier(ctx).ExecContext(ctx, query, loggedInAt, loggedInAt, userID)
	return err
}

func (r *UserMySQLRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	const query = `
		SELECT id, email, full_name, password_hash, status, COALESCE(last_login_at, created_at), created_at, updated_at
		FROM users
		WHERE id = ?
	`
	return scanUser(r.querier(ctx).QueryRowContext(ctx, query, userID))
}

func (r *UserMySQLRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
		SELECT id, email, full_name, password_hash, status, COALESCE(last_login_at, created_at), created_at, updated_at
		FROM users
		WHERE email = ?
	`
	return scanUser(r.querier(ctx).QueryRowContext(ctx, query, email))
}

func (r *UserMySQLRepository) ListByOrganization(ctx context.Context, organizationID string) ([]domain.User, error) {
	const query = `
		SELECT u.id, u.email, u.full_name, u.password_hash, u.status, COALESCE(u.last_login_at, u.created_at), u.created_at, u.updated_at
		FROM users u
		INNER JOIN organization_memberships om ON om.user_id = u.id
		WHERE om.organization_id = ?
		ORDER BY u.created_at DESC
	`
	rows, err := r.querier(ctx).QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.FullName,
			&user.PasswordHash,
			&user.Status,
			&user.LastLoginAt,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func scanUser(row *sql.Row) (*domain.User, error) {
	var user domain.User
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&user.PasswordHash,
		&user.Status,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("user_not_found", "user not found", err)
		}
		return nil, err
	}
	return &user, nil
}
