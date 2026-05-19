package main

import (
	"context"
	"log"

	"github.com/cinemaabyss/microservices/events/internal/adapter/http"
	"github.com/cinemaabyss/microservices/events/internal/adapter/kafka"
	"github.com/cinemaabyss/microservices/events/internal/adapter/logging"
	"github.com/cinemaabyss/microservices/events/internal/config"
	"github.com/cinemaabyss/microservices/events/internal/domain"
	"github.com/cinemaabyss/microservices/events/internal/usecase"
)

func main() {
	cfg := config.Load()
	kafka.WaitForBroker(cfg.KafkaBrokers[0], 30)
	if err := kafka.EnsureTopics(cfg.KafkaBrokers[0], domain.AllTopics()); err != nil {
		log.Fatal(err)
	}

	publisher := kafka.NewPublisher(cfg.KafkaBrokers)
	defer publisher.Close()

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.ConsumerGroup)
	defer consumer.Close()

	clock := domain.SystemClock{}
	factory := domain.NewEventFactory(clock, domain.NanoIDGenerator{Clock: clock})
	publishService := usecase.NewPublishService(publisher)
	consumeService := usecase.NewConsumeService(logging.NewConsumedEventLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := consumer.Start(ctx, consumeService.Process); err != nil {
		log.Fatal(err)
	}

	handler := http.NewHandler(factory, publishService)
	router := http.NewRouter(handler)

	log.Printf("Starting events service on port %s (kafka: %v)", cfg.Port, cfg.KafkaBrokers)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
