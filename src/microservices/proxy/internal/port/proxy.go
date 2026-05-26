package port

import "net/http"

// ReverseProxy — контракт HTTP-прокси к upstream-сервису.
type ReverseProxy interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}
