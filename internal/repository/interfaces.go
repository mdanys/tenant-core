package repository

import (
	"context"
	"time"

	"github.com/acme/tenantcore/internal/domain"
)

type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type OrganizationRepository interface {
	Create(ctx context.Context, organization *domain.Organization) error
	Update(ctx context.Context, organization *domain.Organization) error
	GetByID(ctx context.Context, organizationID string) (*domain.Organization, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Organization, error)
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	UpdateLastLogin(ctx context.Context, userID string, loggedInAt time.Time) error
	GetByID(ctx context.Context, userID string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	ListByOrganization(ctx context.Context, organizationID string) ([]domain.User, error)
}

type MembershipRepository interface {
	Create(ctx context.Context, membership *domain.Membership) error
	UpdateRole(ctx context.Context, organizationID, userID string, role domain.Role) error
	GetByUserAndOrganization(ctx context.Context, userID, organizationID string) (*domain.Membership, error)
}

type InvitationRepository interface {
	Create(ctx context.Context, invitation *domain.Invitation) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Invitation, error)
	MarkAccepted(ctx context.Context, invitationID string, acceptedAt time.Time) error
	ListByOrganization(ctx context.Context, organizationID string) ([]domain.Invitation, error)
}

type SubscriptionRepository interface {
	Upsert(ctx context.Context, subscription *domain.Subscription) error
	GetByOrganizationID(ctx context.Context, organizationID string) (*domain.Subscription, error)
}

type AuditLogRepository interface {
	Create(ctx context.Context, auditLog *domain.AuditLog) error
	ListByOrganization(ctx context.Context, organizationID string, limit int) ([]domain.AuditLog, error)
}

type FeatureFlagRepository interface {
	Upsert(ctx context.Context, featureFlag *domain.FeatureFlag) error
	ListByOrganization(ctx context.Context, organizationID string) ([]domain.FeatureFlag, error)
}

type WebhookRepository interface {
	Create(ctx context.Context, endpoint *domain.WebhookEndpoint) error
	ListByOrganization(ctx context.Context, organizationID string) ([]domain.WebhookEndpoint, error)
}

type RefreshTokenRecord struct {
	JTI            string
	UserID         string
	OrganizationID string
	Role           domain.Role
	ExpiresAt      time.Time
}

type TokenStore interface {
	StoreRefreshToken(ctx context.Context, record RefreshTokenRecord) error
	GetRefreshToken(ctx context.Context, jti string) (*RefreshTokenRecord, error)
	RevokeRefreshToken(ctx context.Context, jti string) error
}

type RateLimiter interface {
	AllowTenant(ctx context.Context, tenantID string, limit int, window time.Duration) (bool, int64, time.Time, error)
}

type InvitationEmailJob struct {
	OrganizationName string `json:"organization_name"`
	RecipientEmail   string `json:"recipient_email"`
	InviterName      string `json:"inviter_name"`
	InviteURL        string `json:"invite_url"`
}

type JobPublisher interface {
	PublishInvitation(ctx context.Context, job InvitationEmailJob) error
}
