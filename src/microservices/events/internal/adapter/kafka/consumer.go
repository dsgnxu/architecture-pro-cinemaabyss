package kafka

import (
	"context"
	"log"
	"time"

	"github.com/cinemaabyss/microservices/events/internal/domain"
	"github.com/cinemaabyss/microservices/events/internal/port"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	groupID string
}

func NewConsumer(brokers []string, groupID string) *Consumer {
	return &Consumer{brokers: brokers, groupID: groupID}
}

func (c *Consumer) Start(ctx context.Context, handler func(context.Context, port.ConsumedMessage) error) error {
	topics := []string{domain.TopicMovie, domain.TopicUser, domain.TopicPayment}
	for _, topic := range topics {
		topic := topic
		go c.consumeTopic(ctx, topic, handler)
	}
	return nil
}

func (c *Consumer) consumeTopic(ctx context.Context, topic string, handler func(context.Context, port.ConsumedMessage) error) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		Topic:    topic,
		GroupID:  c.groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	log.Printf("Kafka consumer started for topic %s", topic)

	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("consumer error on %s: %v", topic, err)
			time.Sleep(time.Second)
			continue
		}

		consumed := port.ConsumedMessage{
			Topic:     topic,
			Partition: msg.Partition,
			Offset:    msg.Offset,
			Key:       string(msg.Key),
			Value:     msg.Value,
		}

		if err := handler(ctx, consumed); err != nil {
			log.Printf("handler error on %s: %v", topic, err)
		}

		if err := reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("commit error on %s: %v", topic, err)
		}
	}
}

func (c *Consumer) Close() error {
	return nil
}
