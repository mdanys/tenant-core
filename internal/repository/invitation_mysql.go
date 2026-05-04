package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/acme/tenantcore/internal/domain"
)

type InvitationMySQLRepository struct {
	baseRepo
}

func NewInvitationMySQLRepository(db *sql.DB) *InvitationMySQLRepository {
	return &InvitationMySQLRepository{baseRepo: baseRepo{db: db}}
}

func (r *InvitationMySQLRepository) Create(ctx context.Context, invitation *domain.Invitation) error {
	const query = `
		INSERT INTO invitations (id, organization_id, email, role, token_hash, invited_by, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.querier(ctx).ExecContext(ctx, query,
		invitation.ID,
		invitation.OrganizationID,
		invitation.Email,
		string(invitation.Role),
		invitation.TokenHash,
		invitation.InvitedBy,
		invitation.ExpiresAt,
		invitation.CreatedAt,
	)
	return err
}

func (r *InvitationMySQLRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Invitation, error) {
	const query = `
		SELECT id, organization_id, email, role, token_hash, invited_by, expires_at, accepted_at, created_at
		FROM invitations
		WHERE token_hash = ?
	`
	row := r.querier(ctx).QueryRowContext(ctx, query, tokenHash)

	var invitation domain.Invitation
	var role string
	var acceptedAt sql.NullTime
	if err := row.Scan(
		&invitation.ID,
		&invitation.OrganizationID,
		&invitation.Email,
		&role,
		&invitation.TokenHash,
		&invitation.InvitedBy,
		&invitation.ExpiresAt,
		&acceptedAt,
		&invitation.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("invitation_not_found", "invitation not found", err)
		}
		return nil, err
	}

	invitation.Role = domain.Role(role)
	if acceptedAt.Valid {
		invitation.AcceptedAt = &acceptedAt.Time
	}
	return &invitation, nil
}

func (r *InvitationMySQLRepository) MarkAccepted(ctx context.Context, invitationID string, acceptedAt time.Time) error {
	const query = `
		UPDATE invitations
		SET accepted_at = ?
		WHERE id = ?
	`
	_, err := r.querier(ctx).ExecContext(ctx, query, acceptedAt, invitationID)
	return err
}

func (r *InvitationMySQLRepository) ListByOrganization(ctx context.Context, organizationID string) ([]domain.Invitation, error) {
	const query = `
		SELECT id, organization_id, email, role, token_hash, invited_by, expires_at, accepted_at, created_at
		FROM invitations
		WHERE organization_id = ?
		ORDER BY created_at DESC
	`
	rows, err := r.querier(ctx).QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	invitations := make([]domain.Invitation, 0)
	for rows.Next() {
		var invitation domain.Invitation
		var role string
		var acceptedAt sql.NullTime
		if err := rows.Scan(
			&invitation.ID,
			&invitation.OrganizationID,
			&invitation.Email,
			&role,
			&invitation.TokenHash,
			&invitation.InvitedBy,
			&invitation.ExpiresAt,
			&acceptedAt,
			&invitation.CreatedAt,
		); err != nil {
			return nil, err
		}
		invitation.Role = domain.Role(role)
		if acceptedAt.Valid {
			invitation.AcceptedAt = &acceptedAt.Time
		}
		invitations = append(invitations, invitation)
	}
	return invitations, rows.Err()
}
