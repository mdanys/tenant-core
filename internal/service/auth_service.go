package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type AuthService struct {
	baseService
	txManager      repository.TxManager
	organizations  repository.OrganizationRepository
	users          repository.UserRepository
	memberships    repository.MembershipRepository
	subscriptions  repository.SubscriptionRepository
	tokenStore     repository.TokenStore
	tokenManager   platformauth.TokenManager
	passwordHasher platformauth.PasswordHasher
}

type RegisterOwnerRequest struct {
	OrganizationName string `json:"organization_name"`
	OrganizationSlug string `json:"organization_slug"`
	FullName         string `json:"full_name"`
	Email            string `json:"email"`
	Password         string `json:"password"`
}

type LoginRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	OrganizationSlug string `json:"organization_slug"`
}

type AuthResponse struct {
	User         domain.User            `json:"user"`
	Organization domain.Organization    `json:"organization"`
	Role         domain.Role            `json:"role"`
	Permissions  []string               `json:"permissions"`
	Tokens       platformauth.TokenPair `json:"tokens"`
}

func NewAuthService(
	txManager repository.TxManager,
	organizations repository.OrganizationRepository,
	users repository.UserRepository,
	memberships repository.MembershipRepository,
	subscriptions repository.SubscriptionRepository,
	auditLogs repository.AuditLogRepository,
	tokenStore repository.TokenStore,
	tokenManager platformauth.TokenManager,
	passwordHasher platformauth.PasswordHasher,
) *AuthService {
	return &AuthService{
		baseService:    baseService{auditLogs: auditLogs},
		txManager:      txManager,
		organizations:  organizations,
		users:          users,
		memberships:    memberships,
		subscriptions:  subscriptions,
		tokenStore:     tokenStore,
		tokenManager:   tokenManager,
		passwordHasher: passwordHasher,
	}
}

func (s *AuthService) RegisterOwner(ctx context.Context, request RegisterOwnerRequest) (*AuthResponse, error) {
	if err := validateRegisterOwner(request); err != nil {
		return nil, err
	}

	email := normalizeEmail(request.Email)
	if _, err := s.users.GetByEmail(ctx, email); err == nil {
		return nil, domain.Conflict("email_taken", "email is already in use", nil)
	} else if !domain.HasErrorCode(err, "user_not_found") {
		return nil, err
	}

	slug := slugify(request.OrganizationSlug)
	if slug == "" {
		slug = slugify(request.OrganizationName)
	}
	if slug == "" {
		return nil, domain.BadRequest("invalid_slug", "organization slug is required", nil)
	}

	if _, err := s.organizations.GetBySlug(ctx, slug); err == nil {
		return nil, domain.Conflict("organization_slug_taken", "organization slug already exists", nil)
	} else if !domain.HasErrorCode(err, "organization_not_found") {
		return nil, err
	}

	passwordHash, err := s.passwordHasher.Hash(request.Password)
	if err != nil {
		return nil, domain.Internal("hash_password_failed", "unable to secure password", err)
	}

	now := time.Now().UTC()
	organization := domain.Organization{
		ID:        uuid.NewString(),
		Name:      strings.TrimSpace(request.OrganizationName),
		Slug:      slug,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	user := domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		FullName:     strings.TrimSpace(request.FullName),
		PasswordHash: passwordHash,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	membership := domain.Membership{
		ID:             uuid.NewString(),
		OrganizationID: organization.ID,
		UserID:         user.ID,
		Role:           domain.RoleAdmin,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	subscription := domain.Subscription{
		ID:             uuid.NewString(),
		OrganizationID: organization.ID,
		Plan:           "trial",
		Status:         "active",
		Seats:          5,
		RenewsAt:       now.Add(14 * 24 * time.Hour),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.txManager.InTx(ctx, func(txCtx context.Context) error {
		if err := s.organizations.Create(txCtx, &organization); err != nil {
			return err
		}
		if err := s.users.Create(txCtx, &user); err != nil {
			return err
		}
		if err := s.memberships.Create(txCtx, &membership); err != nil {
			return err
		}
		if err := s.subscriptions.Upsert(txCtx, &subscription); err != nil {
			return err
		}
		return s.auditLogs.Create(txCtx, &domain.AuditLog{
			ID:             uuid.NewString(),
			OrganizationID: organization.ID,
			ActorUserID:    user.ID,
			Action:         "organization.registered",
			EntityType:     "organization",
			EntityID:       organization.ID,
			Metadata:       `{"role":"ADMIN","source":"register_owner"}`,
			CreatedAt:      now,
		})
	}); err != nil {
		return nil, err
	}

	tokens, err := s.issueAndStoreTokens(ctx, user.ID, organization.ID, membership.Role)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		Organization: organization,
		Role:         membership.Role,
		Permissions:  permissionsSlice(membership.Role),
		Tokens:       tokens,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, request LoginRequest) (*AuthResponse, error) {
	if strings.TrimSpace(request.Email) == "" || strings.TrimSpace(request.Password) == "" || strings.TrimSpace(request.OrganizationSlug) == "" {
		return nil, domain.BadRequest("invalid_login", "email, password, and organization slug are required", nil)
	}

	user, err := s.users.GetByEmail(ctx, normalizeEmail(request.Email))
	if err != nil {
		return nil, domain.Unauthorized("invalid_credentials", "invalid email or password", err)
	}

	if err := s.passwordHasher.Compare(user.PasswordHash, request.Password); err != nil {
		return nil, domain.Unauthorized("invalid_credentials", "invalid email or password", err)
	}

	organization, err := s.organizations.GetBySlug(ctx, slugify(request.OrganizationSlug))
	if err != nil {
		return nil, err
	}

	membership, err := s.memberships.GetByUserAndOrganization(ctx, user.ID, organization.ID)
	if err != nil {
		return nil, domain.Forbidden("membership_required", "user does not belong to this organization", err)
	}

	now := time.Now().UTC()
	if err := s.users.UpdateLastLogin(ctx, user.ID, now); err != nil {
		return nil, err
	}
	user.LastLoginAt = now

	tokens, err := s.issueAndStoreTokens(ctx, user.ID, organization.ID, membership.Role)
	if err != nil {
		return nil, err
	}

	actor := platformauth.Actor{
		UserID:         user.ID,
		OrganizationID: organization.ID,
		Role:           membership.Role,
		Permissions:    domain.RolePermissions(membership.Role),
	}
	if err := s.writeAuditLog(ctx, actor, "auth.login", "user", user.ID, map[string]any{"organization_slug": organization.Slug}); err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         *user,
		Organization: *organization,
		Role:         membership.Role,
		Permissions:  permissionsSlice(membership.Role),
		Tokens:       tokens,
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*platformauth.TokenPair, error) {
	claims, err := s.tokenManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, domain.Unauthorized("invalid_refresh_token", "refresh token is invalid", err)
	}

	record, err := s.tokenStore.GetRefreshToken(ctx, claims.JTI)
	if err != nil {
		return nil, domain.Unauthorized("refresh_token_expired", "refresh token has expired", err)
	}

	if record.UserID != claims.UserID || record.OrganizationID != claims.OrganizationID {
		return nil, domain.Unauthorized("refresh_token_mismatch", "refresh token does not match session", nil)
	}

	tokens, err := s.issueAndStoreTokens(ctx, claims.UserID, claims.OrganizationID, claims.Role)
	if err != nil {
		return nil, err
	}

	if err := s.tokenStore.RevokeRefreshToken(ctx, claims.JTI); err != nil {
		return nil, err
	}

	return &tokens, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	claims, err := s.tokenManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return domain.Unauthorized("invalid_refresh_token", "refresh token is invalid", err)
	}
	return s.tokenStore.RevokeRefreshToken(ctx, claims.JTI)
}

func (s *AuthService) issueAndStoreTokens(ctx context.Context, userID, organizationID string, role domain.Role) (platformauth.TokenPair, error) {
	tokens, err := s.tokenManager.IssueTokens(userID, organizationID, role)
	if err != nil {
		return platformauth.TokenPair{}, domain.Internal("issue_tokens_failed", "unable to issue tokens", err)
	}

	refreshClaims, err := s.tokenManager.ParseRefreshToken(tokens.RefreshToken)
	if err != nil {
		return platformauth.TokenPair{}, domain.Internal("parse_refresh_failed", "unable to parse refresh token", err)
	}

	if err := s.tokenStore.StoreRefreshToken(ctx, repository.RefreshTokenRecord{
		JTI:            refreshClaims.JTI,
		UserID:         userID,
		OrganizationID: organizationID,
		Role:           role,
		ExpiresAt:      refreshClaims.ExpiresAt.Time,
	}); err != nil {
		return platformauth.TokenPair{}, domain.Internal("store_refresh_failed", "unable to persist refresh token", err)
	}

	return tokens, nil
}

func validateRegisterOwner(request RegisterOwnerRequest) error {
	if strings.TrimSpace(request.OrganizationName) == "" {
		return domain.BadRequest("organization_name_required", "organization name is required", nil)
	}
	if strings.TrimSpace(request.FullName) == "" {
		return domain.BadRequest("full_name_required", "full name is required", nil)
	}
	if strings.TrimSpace(request.Email) == "" {
		return domain.BadRequest("email_required", "email is required", nil)
	}
	if len(request.Password) < 8 {
		return domain.BadRequest("weak_password", "password must be at least 8 characters", nil)
	}
	return nil
}

var slugPattern = regexp.MustCompile(`[^a-z0-9-]+`)

func slugify(value string) string {
	slug := strings.ToLower(strings.TrimSpace(value))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = slugPattern.ReplaceAllString(slug, "")
	slug = strings.Trim(slug, "-")
	return slug
}
