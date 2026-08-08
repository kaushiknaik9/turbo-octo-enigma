package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kaushiknaik9/turbo-octo-enigma/tree/main/ratelimiter/internal/config"
)

func main() {
	cfg := config.LoadConfig()
	fmt.Println(cfg.AppName)

	r := chi.NewRouter()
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
