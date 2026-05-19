package port

import (
	"context"

	"github.com/cinemaabyss/microservices/events/internal/domain"
)

type EventPublisher interface {
	Publish(ctx context.Context, topic string, event domain.Event) (domain.PublishResult, error)
	Close() error
}

type ConsumedMessage struct {
	Topic     string
	Partition int
	Offset    int64
	Key       string
	Value     []byte
}

type EventConsumer interface {
	Start(ctx context.Context, handler func(context.Context, ConsumedMessage) error) error
	Close() error
}
