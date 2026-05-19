package main

import (
	"log"
	"net/http"

	httpadapter "github.com/cinemaabyss/microservices/proxy/internal/adapter/http"
	proxyadapter "github.com/cinemaabyss/microservices/proxy/internal/adapter/proxy"
	"github.com/cinemaabyss/microservices/proxy/internal/config"
	"github.com/cinemaabyss/microservices/proxy/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	factory := proxyadapter.Factory{}
	gateway := usecase.NewGatewayService(
		cfg.Migration,
		factory.New(cfg.Monolith),
		factory.New(cfg.Movies),
		factory.New(cfg.Events),
	)

	server := httpadapter.NewServer(gateway)

	log.Printf("Starting proxy service on port %s", cfg.Port)
	log.Printf(
		"Gradual migration: %v, movies migration percent: %d",
		cfg.Migration.GradualMigration,
		cfg.Migration.Percent,
	)
	log.Printf("Upstreams: monolith=%s movies=%s events=%s", cfg.Monolith, cfg.Movies, cfg.Events)

	if err := http.ListenAndServe(":"+cfg.Port, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
