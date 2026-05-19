package http

import (
	"encoding/json"
	"net/http"

	"github.com/cinemaabyss/microservices/proxy/internal/usecase"
)

type Server struct {
	gateway *usecase.GatewayService
}

func NewServer(gateway *usecase.GatewayService) *Server {
	return &Server{gateway: gateway}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/api/movies", s.gateway.ProxyMovies)
	mux.HandleFunc("/api/events/", s.gateway.ProxyEvents)
	mux.HandleFunc("/api/users", s.gateway.ProxyMonolith)
	mux.HandleFunc("/api/payments", s.gateway.ProxyMonolith)
	mux.HandleFunc("/api/subscriptions", s.gateway.ProxyMonolith)
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.gateway.Health())
}
