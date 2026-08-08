package middleware

import (
	"log/slog"
	"net/http"

	"github.com/kaushiknaik9/turbo-octo-enigma/tree/main/ratelimiter/internal/limiter"
	"github.com/kaushiknaik9/turbo-octo-enigma/tree/main/ratelimiter/internal/response"
)

func RateLimitMiddleware(l limiter.Limiter) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIp := r.RemoteAddr
			// Allowed := l.Allow(clientIp)
			Allowed := l.Allow(clientIp)
			if Allowed {
				h.ServeHTTP(w, r)
			} else {
				response.SendJsonResponse(w, 429, "Too many requests")
				// fmt.Println("Too many requests")
				slog.Info("Too Many Requests from IP", slog.String("IP Address", clientIp))
			}
		})
	}
}
