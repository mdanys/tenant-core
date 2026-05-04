package service

import (
	"context"
	"testing"
	"time"

	"github.com/acme/tenantcore/internal/domain"
	"github.com/acme/tenantcore/internal/repository"
)

type invitationMockOrgRepo struct{}

func (invitationMockOrgRepo) Create(ctx context.Context, organization *domain.Organization) error {
	return nil
}
func (invitationMockOrgRepo) Update(ctx context.Context, organization *domain.Organization) error {
	return nil
}
func (invitationMockOrgRepo) GetByID(ctx context.Context, organizationID string) (*domain.Organization, error) {
	return &domain.Organization{ID: organizationID, Name: "Acme"}, nil
}
func (invitationMockOrgRepo) GetBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	return nil, domain.NotFound("organization_not_found", "organization not found", nil)
}

type invitationMockUserRepo struct {
	created *domain.User
}

func (m *invitationMockUserRepo) Create(ctx context.Context, user *domain.User) error {
	m.created = user
	return nil
}
func (m *invitationMockUserRepo) UpdateLastLogin(ctx context.Context, userID string, loggedInAt time.Time) error {
	return nil
}
func (m *invitationMockUserRepo) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	return &domain.User{ID: userID, FullName: "Inviter"}, nil
}
func (m *invitationMockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, domain.NotFound("user_not_found", "user not found", nil)
}
func (m *invitationMockUserRepo) ListByOrganization(ctx context.Context, organizationID string) ([]domain.User, error) {
	return nil, nil
}

type invitationMockMembershipRepo struct {
	created *domain.Membership
}

func (m *invitationMockMembershipRepo) Create(ctx context.Context, membership *domain.Membership) error {
	m.created = membership
	return nil
}
func (m *invitationMockMembershipRepo) UpdateRole(ctx context.Context, organizationID, userID string, role domain.Role) error {
	return nil
}
func (m *invitationMockMembershipRepo) GetByUserAndOrganization(ctx context.Context, userID, organizationID string) (*domain.Membership, error) {
	return nil, domain.NotFound("membership_not_found", "membership not found", nil)
}

type invitationMockRepo struct {
	invitation *domain.Invitation
	acceptedID string
}

func (m *invitationMockRepo) Create(ctx context.Context, invitation *domain.Invitation) error {
	m.invitation = invitation
	return nil
}
func (m *invitationMockRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Invitation, error) {
	return &domain.Invitation{
		ID:             "invite-1",
		OrganizationID: "org-1",
		Email:          "new@acme.test",
		Role:           domain.RoleStaff,
		ExpiresAt:      time.Now().Add(time.Hour),
	}, nil
}
func (m *invitationMockRepo) MarkAccepted(ctx context.Context, invitationID string, acceptedAt time.Time) error {
	m.acceptedID = invitationID
	return nil
}
func (m *invitationMockRepo) ListByOrganization(ctx context.Context, organizationID string) ([]domain.Invitation, error) {
	return nil, nil
}

type invitationMockJobPublisher struct{}

func (invitationMockJobPublisher) PublishInvitation(ctx context.Context, job repository.InvitationEmailJob) error {
	return nil
}

func TestInvitationServiceAcceptCreatesMembership(t *testing.T) {
	userRepo := &invitationMockUserRepo{}
	membershipRepo := &invitationMockMembershipRepo{}
	invitationRepo := &invitationMockRepo{}
	auditRepo := &authMockAuditRepo{}

	svc := NewInvitationService(
		authMockTxManager{},
		invitationMockOrgRepo{},
		userRepo,
		membershipRepo,
		invitationRepo,
		auditRepo,
		invitationMockJobPublisher{},
		authMockTokenManager{},
		authMockHasher{},
		"http://localhost:8080",
		time.Hour,
	)

	err := svc.Accept(context.Background(), AcceptInvitationRequest{
		Token:    "invite-token",
		FullName: "New User",
		Password: "StrongPass!",
	})
	if err != nil {
		t.Fatalf("Accept returned error: %v", err)
	}

	if userRepo.created == nil {
		t.Fatalf("expected user to be created")
	}
	if membershipRepo.created == nil {
		t.Fatalf("expected membership to be created")
	}
	if invitationRepo.acceptedID != "invite-1" {
		t.Fatalf("expected invitation to be marked accepted")
	}
}
