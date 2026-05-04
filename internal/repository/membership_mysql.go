package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/acme/tenantcore/internal/domain"
)

type MembershipMySQLRepository struct {
	baseRepo
}

func NewMembershipMySQLRepository(db *sql.DB) *MembershipMySQLRepository {
	return &MembershipMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *MembershipMySQLRepository) Create(ctx context.Context, membership *domain.Membership) error {
	const query = `
		INSERT INTO organization_memberships (id, organization_id, user_id, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		membership.ID,
		membership.OrganizationID,
		membership.UserID,
		string(membership.Role),
		membership.CreatedAt,
		membership.UpdatedAt,
	)
	return err
}

func (r *MembershipMySQLRepository) UpdateRole(ctx context.Context, organizationID, userID string, role domain.Role) error {
	const query = `
		UPDATE organization_memberships
		SET role = ?, updated_at = UTC_TIMESTAMP()
		WHERE organization_id = ? AND user_id = ?
	`
	result, err := r.querier(ctx).ExecContext(ctx, query, string(role), organizationID, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.NotFound("membership_not_found", "membership not found", nil)
	}
	return nil
}

func (r *MembershipMySQLRepository) GetByUserAndOrganization(ctx context.Context, userID, organizationID string) (*domain.Membership, error) {
	const query = `
		SELECT id, organization_id, user_id, role, created_at, updated_at
		FROM organization_memberships
		WHERE user_id = ? AND organization_id = ?
	`
	row := r.querier(ctx).QueryRowContext(ctx, query, userID, organizationID)

	var membership domain.Membership
	var role string
	if err := row.Scan(
		&membership.ID,
		&membership.OrganizationID,
		&membership.UserID,
		&role,
		&membership.CreatedAt,
		&membership.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("membership_not_found", "membership not found", err)
		}
		return nil, err
	}

	membership.Role = domain.Role(role)
	return &membership, nil
}
