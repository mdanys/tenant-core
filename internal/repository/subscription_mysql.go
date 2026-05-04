package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/acme/tenantcore/internal/domain"
)

type SubscriptionMySQLRepository struct {
	baseRepo
}

func NewSubscriptionMySQLRepository(db *sql.DB) *SubscriptionMySQLRepository {
	return &SubscriptionMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *SubscriptionMySQLRepository) Upsert(ctx context.Context, subscription *domain.Subscription) error {
	const query = `
		INSERT INTO subscriptions (id, organization_id, plan, status, seats, renews_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			plan = VALUES(plan),
			status = VALUES(status),
			seats = VALUES(seats),
			renews_at = VALUES(renews_at),
			updated_at = VALUES(updated_at)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		subscription.ID,
		subscription.OrganizationID,
		subscription.Plan,
		subscription.Status,
		subscription.Seats,
		subscription.RenewsAt,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	)
	return err
}

func (r *SubscriptionMySQLRepository) GetByOrganizationID(ctx context.Context, organizationID string) (*domain.Subscription, error) {
	const query = `
		SELECT id, organization_id, plan, status, seats, renews_at, created_at, updated_at
		FROM subscriptions
		WHERE organization_id = ?
	`
	row := r.querier(ctx).QueryRowContext(ctx, query, organizationID)
	var subscription domain.Subscription
	if err := row.Scan(
		&subscription.ID,
		&subscription.OrganizationID,
		&subscription.Plan,
		&subscription.Status,
		&subscription.Seats,
		&subscription.RenewsAt,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("subscription_not_found", "subscription not found", err)
		}
		return nil, err
	}
	return &subscription, nil
}
