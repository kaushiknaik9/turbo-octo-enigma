package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/balancer"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/config"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/health"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/proxy"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/response"
)

func main() {
	cfg := config.ConfigLoad()

	var backends []*backend.Backend
	for _, backendUrl := range cfg.Backends {
		u, err := url.Parse(backendUrl)
		response.Error_not_nil(err, "error in all backends")
		rp := httputil.NewSingleHostReverseProxy(u)
		b := backend.NewBackend(u, true, rp)

		backends = append(backends, b)
	}

	// scheduler := balancer.NewRoundRobin(backends)
	// randomScheduler := balancer.NewRandom(backends)
	leastScheduler := balancer.NewLeastConnection(backends)

	healthChecker := health.NewHealthCheck(backends)
	go healthChecker.Start()

	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		selected, ok := leastScheduler.NextBackend()
		if !ok {
			http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
			return
		}
		proxy.Proxy(w, r, selected)
	})

	http.ListenAndServe(":2007", r)
}
