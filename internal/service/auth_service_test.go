package service

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type authMockTxManager struct{}

func (authMockTxManager) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type authMockOrganizationRepo struct {
	created *domain.Organization
}

func (m *authMockOrganizationRepo) Create(ctx context.Context, organization *domain.Organization) error {
	m.created = organization
	return nil
}
func (m *authMockOrganizationRepo) Update(ctx context.Context, organization *domain.Organization) error {
	return nil
}
func (m *authMockOrganizationRepo) GetByID(ctx context.Context, organizationID string) (*domain.Organization, error) {
	return nil, domain.NotFound("organization_not_found", "organization not found", nil)
}
func (m *authMockOrganizationRepo) GetBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	return nil, domain.NotFound("organization_not_found", "organization not found", nil)
}

type authMockUserRepo struct {
	created *domain.User
}

func (m *authMockUserRepo) Create(ctx context.Context, user *domain.User) error {
	m.created = user
	return nil
}
func (m *authMockUserRepo) UpdateLastLogin(ctx context.Context, userID string, loggedInAt time.Time) error {
	return nil
}
func (m *authMockUserRepo) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	return nil, domain.NotFound("user_not_found", "user not found", nil)
}
func (m *authMockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, domain.NotFound("user_not_found", "user not found", nil)
}
func (m *authMockUserRepo) ListByOrganization(ctx context.Context, organizationID string) ([]domain.User, error) {
	return nil, nil
}

type authMockMembershipRepo struct {
	created *domain.Membership
}

func (m *authMockMembershipRepo) Create(ctx context.Context, membership *domain.Membership) error {
	m.created = membership
	return nil
}
func (m *authMockMembershipRepo) UpdateRole(ctx context.Context, organizationID, userID string, role domain.Role) error {
	return nil
}
func (m *authMockMembershipRepo) GetByUserAndOrganization(ctx context.Context, userID, organizationID string) (*domain.Membership, error) {
	return nil, domain.NotFound("membership_not_found", "membership not found", nil)
}

type authMockSubscriptionRepo struct {
	created *domain.Subscription
}

func (m *authMockSubscriptionRepo) Upsert(ctx context.Context, subscription *domain.Subscription) error {
	m.created = subscription
	return nil
}
func (m *authMockSubscriptionRepo) GetByOrganizationID(ctx context.Context, organizationID string) (*domain.Subscription, error) {
	return nil, domain.NotFound("subscription_not_found", "subscription not found", nil)
}

type authMockAuditRepo struct {
	created []*domain.AuditLog
}

func (m *authMockAuditRepo) Create(ctx context.Context, auditLog *domain.AuditLog) error {
	m.created = append(m.created, auditLog)
	return nil
}
func (m *authMockAuditRepo) ListByOrganization(ctx context.Context, organizationID string, limit int) ([]domain.AuditLog, error) {
	return nil, nil
}

type authMockTokenStore struct {
	record *repository.RefreshTokenRecord
}

func (m *authMockTokenStore) StoreRefreshToken(ctx context.Context, record repository.RefreshTokenRecord) error {
	m.record = &record
	return nil
}
func (m *authMockTokenStore) GetRefreshToken(ctx context.Context, jti string) (*repository.RefreshTokenRecord, error) {
	return m.record, nil
}
func (m *authMockTokenStore) RevokeRefreshToken(ctx context.Context, jti string) error {
	return nil
}

type authMockTokenManager struct{}

func (authMockTokenManager) IssueTokens(userID, organizationID string, role domain.Role) (platformauth.TokenPair, error) {
	return platformauth.TokenPair{
		AccessToken:           "access",
		RefreshToken:          "refresh",
		AccessTokenExpiresIn:  time.Minute * 15,
		RefreshTokenExpiresIn: time.Hour * 24,
	}, nil
}
func (authMockTokenManager) ParseAccessToken(raw string) (*platformauth.TokenClaims, error) {
	return &platformauth.TokenClaims{}, nil
}
func (authMockTokenManager) ParseRefreshToken(raw string) (*platformauth.TokenClaims, error) {
	return &platformauth.TokenClaims{
		UserID:         "user-1",
		OrganizationID: "org-1",
		Role:           domain.RoleAdmin,
		JTI:            "jti-1",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}, nil
}
func (authMockTokenManager) HashOpaqueToken(value string) string {
	return value
}

type authMockHasher struct{}

func (authMockHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}
func (authMockHasher) Compare(hash, password string) error {
	return nil
}

func TestAuthServiceRegisterOwner(t *testing.T) {
	orgRepo := &authMockOrganizationRepo{}
	userRepo := &authMockUserRepo{}
	membershipRepo := &authMockMembershipRepo{}
	subscriptionRepo := &authMockSubscriptionRepo{}
	auditRepo := &authMockAuditRepo{}
	tokenStore := &authMockTokenStore{}

	svc := NewAuthService(
		authMockTxManager{},
		orgRepo,
		userRepo,
		membershipRepo,
		subscriptionRepo,
		auditRepo,
		tokenStore,
		authMockTokenManager{},
		authMockHasher{},
	)

	response, err := svc.RegisterOwner(context.Background(), RegisterOwnerRequest{
		OrganizationName: "Acme",
		OrganizationSlug: "acme",
		FullName:         "Jane Founder",
		Email:            "jane@acme.test",
		Password:         "Str0ngPass!",
	})
	if err != nil {
		t.Fatalf("RegisterOwner returned error: %v", err)
	}

	if response.Role != domain.RoleAdmin {
		t.Fatalf("expected admin role, got %s", response.Role)
	}
	if orgRepo.created == nil || userRepo.created == nil || membershipRepo.created == nil || subscriptionRepo.created == nil {
		t.Fatalf("expected related entities to be created")
	}
	if tokenStore.record == nil {
		t.Fatalf("expected refresh token to be stored")
	}
}
