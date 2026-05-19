package kafka

import (
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

// EnsureTopics creates required topics if they are missing (idempotent).
func EnsureTopics(broker string, topics []string) error {
	conn, err := kafka.Dial("tcp", broker)
	if err != nil {
		return fmt.Errorf("dial kafka: %w", err)
	}
	defer conn.Close()

	existing, err := conn.ReadPartitions()
	if err != nil {
		return fmt.Errorf("read partitions: %w", err)
	}

	known := make(map[string]struct{}, len(existing))
	for _, p := range existing {
		known[p.Topic] = struct{}{}
	}

	var toCreate []kafka.TopicConfig
	for _, topic := range topics {
		if _, ok := known[topic]; ok {
			continue
		}
		toCreate = append(toCreate, kafka.TopicConfig{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		})
	}

	if len(toCreate) == 0 {
		log.Printf("Kafka topics already exist: %v", topics)
		return nil
	}

	if err := conn.CreateTopics(toCreate...); err != nil {
		return fmt.Errorf("create topics: %w", err)
	}

	created := make([]string, len(toCreate))
	for i, cfg := range toCreate {
		created[i] = cfg.Topic
	}
	log.Printf("Created Kafka topics: %v", created)
	return nil
}
