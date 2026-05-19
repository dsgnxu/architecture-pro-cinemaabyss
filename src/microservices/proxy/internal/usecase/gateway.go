package usecase

import (
	"math/rand"
	"net/http"

	"github.com/cinemaabyss/microservices/proxy/internal/domain"
	"github.com/cinemaabyss/microservices/proxy/internal/port"
)

type GatewayService struct {
	migration domain.MoviesMigrationPolicy
	monolith  port.ReverseProxy
	movies    port.ReverseProxy
	events    port.ReverseProxy
	randN     func(int) int
}

func NewGatewayService(
	migration domain.MoviesMigrationPolicy,
	monolith, movies, events port.ReverseProxy,
) *GatewayService {
	return &GatewayService{
		migration: migration,
		monolith:  monolith,
		movies:    movies,
		events:    events,
		randN:     rand.Intn,
	}
}

func (g *GatewayService) Health() map[string]bool {
	return map[string]bool{"status": true}
}

func (g *GatewayService) ProxyMovies(w http.ResponseWriter, r *http.Request) {
	if g.migration.UseMoviesService(g.randN) {
		g.movies.ServeHTTP(w, r)
		return
	}
	g.monolith.ServeHTTP(w, r)
}

func (g *GatewayService) ProxyMonolith(w http.ResponseWriter, r *http.Request) {
	g.monolith.ServeHTTP(w, r)
}

func (g *GatewayService) ProxyEvents(w http.ResponseWriter, r *http.Request) {
	g.events.ServeHTTP(w, r)
}
