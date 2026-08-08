package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kaushiknaik9/turbo-octo-enigma/tree/main/ratelimiter/internal/config"
	"github.com/kaushiknaik9/turbo-octo-enigma/tree/main/ratelimiter/internal/limiter"
	"github.com/kaushiknaik9/turbo-octo-enigma/tree/main/ratelimiter/internal/middleware"
)

func main() {
	cfg := config.LoadConfig()

	// l := limiter.NewFixedWindowLimiter(cfg.RateLimit.Limit, cfg.RateLimit.Window)
	// l := limiter.NewSlidingWindowLimiter(cfg.RateLimit.Limit, cfg.RateLimit.Window)
	// l := limiter.NewTokenBucketLimiter(cfg.Capacity, cfg.Refil_Rate)
	l := limiter.NewLeakyBucketLimiter(cfg.Capacity, cfg.Leak_Rate)

	r := chi.NewRouter()

	r.Use(middleware.RateLimitMiddleware(l))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode("Server 1 Started")
	})
	r.Get("/rate", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode("Rate limit not reached")
	})

	err := http.ListenAndServe(cfg.Host, r)
	if err != nil {
		log.Fatalf("error server cant be started: %v", err)
	}
}
