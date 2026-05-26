package kafka

import (
	"context"
	"log"

	"github.com/cinemaabyss/microservices/events/internal/domain"
	"github.com/segmentio/kafka-go"
)

type Publisher struct {
	writers map[string]*kafka.Writer
}

func NewPublisher(brokers []string) *Publisher {
	return &Publisher{
		writers: map[string]*kafka.Writer{
			domain.TopicMovie:   newWriter(brokers, domain.TopicMovie),
			domain.TopicUser:    newWriter(brokers, domain.TopicUser),
			domain.TopicPayment: newWriter(brokers, domain.TopicPayment),
		},
	}
}

func newWriter(brokers []string, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
	}
}

func (p *Publisher) Publish(ctx context.Context, topic string, event domain.Event) (domain.PublishResult, error) {
	writer, ok := p.writers[topic]
	if !ok {
		return domain.PublishResult{}, domain.ErrUnknownTopic
	}

	eventBytes, err := encodeEvent(event)
	if err != nil {
		return domain.PublishResult{}, err
	}

	msg := kafka.Message{
		Key:   []byte(event.ID),
		Value: eventBytes,
	}

	if err := writer.WriteMessages(ctx, msg); err != nil {
		return domain.PublishResult{}, err
	}

	log.Printf("Published event to topic=%s partition=%d offset=%d id=%s", topic, msg.Partition, msg.Offset, event.ID)

	return domain.PublishResult{
		Status:    "success",
		Partition: msg.Partition,
		Offset:    msg.Offset,
		Event:     event,
	}, nil
}

func (p *Publisher) Close() error {
	for _, writer := range p.writers {
		if err := writer.Close(); err != nil {
			return err
		}
	}
	return nil
}
