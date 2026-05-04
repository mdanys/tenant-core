package repository

import (
	"context"
	"database/sql"

	"github.com/acme/tenantcore/internal/domain"
)

type WebhookMySQLRepository struct {
	baseRepo
}

func NewWebhookMySQLRepository(db *sql.DB) *WebhookMySQLRepository {
	return &WebhookMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *WebhookMySQLRepository) Create(ctx context.Context, endpoint *domain.WebhookEndpoint) error {
	const query = `
		INSERT INTO webhook_endpoints (id, organization_id, url, secret, subscribed_to, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		endpoint.ID,
		endpoint.OrganizationID,
		endpoint.URL,
		endpoint.Secret,
		endpoint.SubscribedTo,
		endpoint.CreatedAt,
	)
	return err
}

func (r *WebhookMySQLRepository) ListByOrganization(ctx context.Context, organizationID string) ([]domain.WebhookEndpoint, error) {
	const query = `
		SELECT id, organization_id, url, secret, subscribed_to, created_at
		FROM webhook_endpoints
		WHERE organization_id = ?
		ORDER BY created_at DESC
	`
	rows, err := r.querier(ctx).QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	endpoints := make([]domain.WebhookEndpoint, 0)
	for rows.Next() {
		var endpoint domain.WebhookEndpoint
		if err := rows.Scan(
			&endpoint.ID,
			&endpoint.OrganizationID,
			&endpoint.URL,
			&endpoint.Secret,
			&endpoint.SubscribedTo,
			&endpoint.CreatedAt,
		); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints, rows.Err()
}
