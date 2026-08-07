package proxy

import (
	"net/http"

	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
)

func Proxy(w http.ResponseWriter, r *http.Request, backend *backend.Backend) {
	backend.ReverseProxy.ServeHTTP(w, r)
	backend.DecrementConnections()
}
