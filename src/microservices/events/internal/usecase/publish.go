package usecase

import (
	"context"

	"github.com/cinemaabyss/microservices/events/internal/domain"
	"github.com/cinemaabyss/microservices/events/internal/port"
)

type PublishService struct {
	publisher port.EventPublisher
}

func NewPublishService(publisher port.EventPublisher) *PublishService {
	return &PublishService{publisher: publisher}
}

func (s *PublishService) Publish(ctx context.Context, event domain.Event) (domain.PublishResult, error) {
	topic := event.Topic()
	if topic == "" {
		return domain.PublishResult{}, domain.ErrUnknownEventType
	}

	return s.publisher.Publish(ctx, topic, event)
}
