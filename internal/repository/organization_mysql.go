package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/acme/tenantcore/internal/domain"
)

type OrganizationMySQLRepository struct {
	baseRepo
}

func NewOrganizationMySQLRepository(db *sql.DB) *OrganizationMySQLRepository {
	return &OrganizationMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *OrganizationMySQLRepository) Create(ctx context.Context, organization *domain.Organization) error {
	const query = `
		INSERT INTO organizations (id, name, slug, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		organization.ID,
		organization.Name,
		organization.Slug,
		organization.Status,
		organization.CreatedAt,
		organization.UpdatedAt,
	)
	return err
}

func (r *OrganizationMySQLRepository) Update(ctx context.Context, organization *domain.Organization) error {
	const query = `
		UPDATE organizations
		SET name = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := r.querier(ctx).ExecContext(ctx, query,
		organization.Name,
		organization.Status,
		organization.UpdatedAt,
		organization.ID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.NotFound("organization_not_found", "organization not found", nil)
	}
	return nil
}

func (r *OrganizationMySQLRepository) GetByID(ctx context.Context, organizationID string) (*domain.Organization, error) {
	const query = `
		SELECT id, name, slug, status, created_at, updated_at
		FROM organizations
		WHERE id = ?
	`
	return scanOrganization(r.querier(ctx).QueryRowContext(ctx, query, organizationID))
}

func (r *OrganizationMySQLRepository) GetBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	const query = `
		SELECT id, name, slug, status, created_at, updated_at
		FROM organizations
		WHERE slug = ?
	`
	return scanOrganization(r.querier(ctx).QueryRowContext(ctx, query, slug))
}

func scanOrganization(row *sql.Row) (*domain.Organization, error) {
	var organization domain.Organization
	if err := row.Scan(
		&organization.ID,
		&organization.Name,
		&organization.Slug,
		&organization.Status,
		&organization.CreatedAt,
		&organization.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("organization_not_found", "organization not found", err)
		}
		return nil, err
	}
	return &organization, nil
}
