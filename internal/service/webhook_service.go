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

type WebhookService struct {
	baseService
	webhooks repository.WebhookRepository
}

func NewWebhookService(webhooks repository.WebhookRepository, auditLogs repository.AuditLogRepository) *WebhookService {
	return &WebhookService{
		baseService: baseService{auditLogs: auditLogs},
		webhooks:    webhooks,
	}
}

func (s *WebhookService) List(ctx context.Context, organizationID string) ([]domain.WebhookEndpoint, error) {
	return s.webhooks.ListByOrganization(ctx, organizationID)
}

func (s *WebhookService) Create(ctx context.Context, actor platformauth.Actor, url string, events []string) (*domain.WebhookEndpoint, error) {
	if strings.TrimSpace(url) == "" {
		return nil, domain.BadRequest("webhook_url_required", "webhook url is required", nil)
	}
	endpoint := &domain.WebhookEndpoint{
		ID:             uuid.NewString(),
		OrganizationID: actor.OrganizationID,
		URL:            strings.TrimSpace(url),
		Secret:         uuid.NewString(),
		SubscribedTo:   strings.Join(events, ","),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.webhooks.Create(ctx, endpoint); err != nil {
		return nil, err
	}
	if err := s.writeAuditLog(ctx, actor, "webhook.created", "webhook", endpoint.ID, map[string]any{"url": endpoint.URL}); err != nil {
		return nil, err
	}
	return endpoint, nil
}
