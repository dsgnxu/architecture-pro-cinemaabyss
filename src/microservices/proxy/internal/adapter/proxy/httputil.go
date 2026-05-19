package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/cinemaabyss/microservices/proxy/internal/port"
)

type Factory struct{}

func (Factory) New(target *url.URL) port.ReverseProxy {
	reverseProxy := httputil.NewSingleHostReverseProxy(target)
	reverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("proxy error for %s %s -> %s: %v", r.Method, r.URL.Path, target.Host, err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
	}
	return reverseProxy
}
