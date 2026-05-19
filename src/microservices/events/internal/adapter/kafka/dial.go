package kafka

import (
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func WaitForBroker(broker string, attempts int) {
	for attempt := 1; attempt <= attempts; attempt++ {
		conn, err := kafka.Dial("tcp", broker)
		if err == nil {
			_ = conn.Close()
			log.Printf("Connected to Kafka at %s", broker)
			return
		}
		log.Printf("Waiting for Kafka (%d/%d): %v", attempt, attempts, err)
		time.Sleep(time.Second)
	}
	log.Fatal("Kafka is not available")
}
