package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type InvitationService struct {
	baseService
	txManager      repository.TxManager
	organizations  repository.OrganizationRepository
	users          repository.UserRepository
	memberships    repository.MembershipRepository
	invitations    repository.InvitationRepository
	jobs           repository.JobPublisher
	tokenManager   platformauth.TokenManager
	passwordHasher platformauth.PasswordHasher
	baseURL        string
	inviteTTL      time.Duration
}

type CreateInvitationRequest struct {
	Email string      `json:"email"`
	Role  domain.Role `json:"role"`
}

type AcceptInvitationRequest struct {
	Token    string `json:"token"`
	FullName string `json:"full_name"`
	Password string `json:"password"`
}

func NewInvitationService(
	txManager repository.TxManager,
	organizations repository.OrganizationRepository,
	users repository.UserRepository,
	memberships repository.MembershipRepository,
	invitations repository.InvitationRepository,
	auditLogs repository.AuditLogRepository,
	jobs repository.JobPublisher,
	tokenManager platformauth.TokenManager,
	passwordHasher platformauth.PasswordHasher,
	baseURL string,
	inviteTTL time.Duration,
) *InvitationService {
	return &InvitationService{
		baseService:    baseService{auditLogs: auditLogs},
		txManager:      txManager,
		organizations:  organizations,
		users:          users,
		memberships:    memberships,
		invitations:    invitations,
		jobs:           jobs,
		tokenManager:   tokenManager,
		passwordHasher: passwordHasher,
		baseURL:        strings.TrimRight(baseURL, "/"),
		inviteTTL:      inviteTTL,
	}
}

func (s *InvitationService) Create(ctx context.Context, actor platformauth.Actor, request CreateInvitationRequest) (*domain.Invitation, string, error) {
	if strings.TrimSpace(request.Email) == "" {
		return nil, "", domain.BadRequest("email_required", "email is required", nil)
	}
	if request.Role != domain.RoleAdmin && request.Role != domain.RoleStaff && request.Role != domain.RoleViewer {
		return nil, "", domain.BadRequest("invalid_role", "role must be ADMIN, STAFF, or VIEWER", nil)
	}

	organization, err := s.organizations.GetByID(ctx, actor.OrganizationID)
	if err != nil {
		return nil, "", err
	}
	inviter, err := s.users.GetByID(ctx, actor.UserID)
	if err != nil {
		return nil, "", err
	}

	rawToken := uuid.NewString()
	now := time.Now().UTC()
	invitation := &domain.Invitation{
		ID:             uuid.NewString(),
		OrganizationID: actor.OrganizationID,
		Email:          normalizeEmail(request.Email),
		Role:           request.Role,
		TokenHash:      s.tokenManager.HashOpaqueToken(rawToken),
		InvitedBy:      actor.UserID,
		ExpiresAt:      now.Add(s.inviteTTL),
		CreatedAt:      now,
	}

	if err := s.invitations.Create(ctx, invitation); err != nil {
		return nil, "", err
	}

	inviteURL := s.baseURL + "/accept-invitation?token=" + rawToken
	if err := s.jobs.PublishInvitation(ctx, repository.InvitationEmailJob{
		OrganizationName: organization.Name,
		RecipientEmail:   invitation.Email,
		InviterName:      inviter.FullName,
		InviteURL:        inviteURL,
	}); err != nil {
		return nil, "", err
	}

	if err := s.writeAuditLog(ctx, actor, "invitation.created", "invitation", invitation.ID, map[string]any{
		"email": invitation.Email,
		"role":  invitation.Role,
	}); err != nil {
		return nil, "", err
	}

	return invitation, rawToken, nil
}

func (s *InvitationService) Accept(ctx context.Context, request AcceptInvitationRequest) error {
	if strings.TrimSpace(request.Token) == "" {
		return domain.BadRequest("token_required", "invitation token is required", nil)
	}

	invitation, err := s.invitations.GetByTokenHash(ctx, s.tokenManager.HashOpaqueToken(request.Token))
	if err != nil {
		return err
	}
	if invitation.AcceptedAt != nil {
		return domain.Conflict("invitation_already_accepted", "invitation has already been accepted", nil)
	}
	if time.Now().UTC().After(invitation.ExpiresAt) {
		return domain.BadRequest("invitation_expired", "invitation has expired", nil)
	}

	now := time.Now().UTC()
	return s.txManager.InTx(ctx, func(txCtx context.Context) error {
		user, err := s.users.GetByEmail(txCtx, invitation.Email)
		if err != nil && !domain.HasErrorCode(err, "user_not_found") {
			return err
		}

		if user == nil {
			if strings.TrimSpace(request.FullName) == "" || len(request.Password) < 8 {
				return domain.BadRequest("profile_required", "full name and a password of at least 8 characters are required", nil)
			}

			passwordHash, err := s.passwordHasher.Hash(request.Password)
			if err != nil {
				return domain.Internal("hash_password_failed", "unable to secure password", err)
			}

			user = &domain.User{
				ID:           uuid.NewString(),
				Email:        invitation.Email,
				FullName:     strings.TrimSpace(request.FullName),
				PasswordHash: passwordHash,
				Status:       "active",
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if err := s.users.Create(txCtx, user); err != nil {
				return err
			}
		}

		if _, err := s.memberships.GetByUserAndOrganization(txCtx, user.ID, invitation.OrganizationID); err == nil {
			return domain.Conflict("membership_exists", "user already belongs to this organization", nil)
		} else if !domain.HasErrorCode(err, "membership_not_found") {
			return err
		}

		if err := s.memberships.Create(txCtx, &domain.Membership{
			ID:             uuid.NewString(),
			OrganizationID: invitation.OrganizationID,
			UserID:         user.ID,
			Role:           invitation.Role,
			CreatedAt:      now,
			UpdatedAt:      now,
		}); err != nil {
			return err
		}

		if err := s.invitations.MarkAccepted(txCtx, invitation.ID, now); err != nil {
			return err
		}

		return s.auditLogs.Create(txCtx, &domain.AuditLog{
			ID:             uuid.NewString(),
			OrganizationID: invitation.OrganizationID,
			ActorUserID:    user.ID,
			Action:         "invitation.accepted",
			EntityType:     "invitation",
			EntityID:       invitation.ID,
			Metadata:       `{"source":"accept_invitation"}`,
			CreatedAt:      now,
		})
	})
}
