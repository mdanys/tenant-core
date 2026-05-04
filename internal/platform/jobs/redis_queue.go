package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/acme/tenantcore/internal/repository"
)

const invitationQueueKey = "queue:invitation-emails"

type RedisPublisher struct {
	client *redis.Client
}

func NewRedisPublisher(client *redis.Client) *RedisPublisher {
	return &RedisPublisher{client: client}
}

func (p *RedisPublisher) PublishInvitation(ctx context.Context, job repository.InvitationEmailJob) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return p.client.RPush(ctx, invitationQueueKey, payload).Err()
}

type Worker struct {
	client *redis.Client
}

func NewWorker(client *redis.Client) *Worker {
	return &Worker{client: client}
}

func (w *Worker) ConsumeInvitationEmails(ctx context.Context, handler func(context.Context, repository.InvitationEmailJob) error) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			result, err := w.client.BLPop(ctx, 5*time.Second, invitationQueueKey).Result()
			if err != nil {
				if err == redis.Nil {
					continue
				}
				return err
			}

			if len(result) != 2 {
				continue
			}

			var job repository.InvitationEmailJob
			if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
				return fmt.Errorf("decode invitation job: %w", err)
			}

			if err := handler(ctx, job); err != nil {
				return err
			}
		}
	}
}
