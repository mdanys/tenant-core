package repository

import (
	"context"
	"database/sql"

	"github.com/acme/tenantcore/internal/domain"
)

type AuditLogMySQLRepository struct {
	baseRepo
}

func NewAuditLogMySQLRepository(db *sql.DB) *AuditLogMySQLRepository {
	return &AuditLogMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *AuditLogMySQLRepository) Create(ctx context.Context, auditLog *domain.AuditLog) error {
	const query = `
		INSERT INTO audit_logs (id, organization_id, actor_user_id, action, entity_type, entity_id, metadata, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		auditLog.ID,
		auditLog.OrganizationID,
		auditLog.ActorUserID,
		auditLog.Action,
		auditLog.EntityType,
		auditLog.EntityID,
		auditLog.Metadata,
		auditLog.CreatedAt,
	)
	return err
}

func (r *AuditLogMySQLRepository) ListByOrganization(ctx context.Context, organizationID string, limit int) ([]domain.AuditLog, error) {
	const query = `
		SELECT id, organization_id, actor_user_id, action, entity_type, entity_id, metadata, created_at
		FROM audit_logs
		WHERE organization_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`
	rows, err := r.querier(ctx).QueryContext(ctx, query, organizationID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]domain.AuditLog, 0)
	for rows.Next() {
		var logEntry domain.AuditLog
		if err := rows.Scan(
			&logEntry.ID,
			&logEntry.OrganizationID,
			&logEntry.ActorUserID,
			&logEntry.Action,
			&logEntry.EntityType,
			&logEntry.EntityID,
			&logEntry.Metadata,
			&logEntry.CreatedAt,
		); err != nil {
			return nil, err
		}
		logs = append(logs, logEntry)
	}
	return logs, rows.Err()
}
