package auth

import (
	"context"

	"github.com/acme/tenantcore/internal/domain"
)

type contextKey string

const actorContextKey contextKey = "actor"

type Actor struct {
	UserID         string
	OrganizationID string
	Role           domain.Role
	Permissions    map[string]struct{}
	RequestID      string
}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey, actor)
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	value := ctx.Value(actorContextKey)
	actor, ok := value.(Actor)
	return actor, ok
}

func MustActor(ctx context.Context) Actor {
	actor, _ := ActorFromContext(ctx)
	return actor
}
