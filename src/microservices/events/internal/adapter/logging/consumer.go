package logging

import (
	"context"
	"log"

	"github.com/cinemaabyss/microservices/events/internal/port"
)

type ConsumedEventLogger struct{}

func NewConsumedEventLogger() ConsumedEventLogger {
	return ConsumedEventLogger{}
}

func (ConsumedEventLogger) Log(ctx context.Context, msg port.ConsumedMessage) error {
	_ = ctx
	log.Printf(
		"Consumed event from topic=%s partition=%d offset=%d key=%s payload=%s",
		msg.Topic,
		msg.Partition,
		msg.Offset,
		msg.Key,
		string(msg.Value),
	)
	return nil
}
