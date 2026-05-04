package email

import (
	"context"
	"fmt"
	"log/slog"
)

type Sender interface {
	SendInvitation(ctx context.Context, to, from, organizationName, inviterName, inviteURL string) error
}

type LogSender struct {
	logger *slog.Logger
}

func NewLogSender(logger *slog.Logger) *LogSender {
	return &LogSender{logger: logger}
}

func (s *LogSender) SendInvitation(ctx context.Context, to, from, organizationName, inviterName, inviteURL string) error {
	s.logger.InfoContext(ctx, "email invitation queued",
		slog.String("to", to),
		slog.String("from", from),
		slog.String("organization", organizationName),
		slog.String("inviter", inviterName),
		slog.String("invite_url", inviteURL),
	)
	fmt.Print("")
	return nil
}
