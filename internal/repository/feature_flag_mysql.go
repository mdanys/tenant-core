package repository

import (
	"context"
	"database/sql"

	"github.com/acme/tenantcore/internal/domain"
)

type FeatureFlagMySQLRepository struct {
	baseRepo
}

func NewFeatureFlagMySQLRepository(db *sql.DB) *FeatureFlagMySQLRepository {
	return &FeatureFlagMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *FeatureFlagMySQLRepository) Upsert(ctx context.Context, featureFlag *domain.FeatureFlag) error {
	const query = `
		INSERT INTO feature_flags (id, organization_id, flag_key, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			enabled = VALUES(enabled),
			updated_at = VALUES(updated_at)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		featureFlag.ID,
		featureFlag.OrganizationID,
		featureFlag.Key,
		featureFlag.Enabled,
		featureFlag.CreatedAt,
		featureFlag.UpdatedAt,
	)
	return err
}

func (r *FeatureFlagMySQLRepository) ListByOrganization(ctx context.Context, organizationID string) ([]domain.FeatureFlag, error) {
	const query = `
		SELECT id, organization_id, flag_key, enabled, created_at, updated_at
		FROM feature_flags
		WHERE organization_id = ?
		ORDER BY flag_key ASC
	`
	rows, err := r.querier(ctx).QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flags := make([]domain.FeatureFlag, 0)
	for rows.Next() {
		var featureFlag domain.FeatureFlag
		if err := rows.Scan(
			&featureFlag.ID,
			&featureFlag.OrganizationID,
			&featureFlag.Key,
			&featureFlag.Enabled,
			&featureFlag.CreatedAt,
			&featureFlag.UpdatedAt,
		); err != nil {
			return nil, err
		}
		flags = append(flags, featureFlag)
	}
	return flags, rows.Err()
}
