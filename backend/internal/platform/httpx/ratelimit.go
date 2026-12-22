package httpx

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"hambaa/internal/platform/apperr"
)

// RateLimit limits requests per client IP on this instance.
// TODO: move counters to Valkey so limits hold across instances (S2).
func RateLimit(perMinute, burst int) func(http.Handler) http.Handler {
	type client struct {
		limiter *rate.Limiter
		seen    time.Time
	}
	var (
		mu      sync.Mutex
		clients = map[string]*client{}
		every   = rate.Every(time.Minute / time.Duration(perMinute))
	)

	go func() {
		for range time.Tick(time.Minute) {
			mu.Lock()
			for ip, c := range clients {
				if time.Since(c.seen) > 10*time.Minute {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			mu.Lock()
			c, ok := clients[ip]
			if !ok {
				c = &client{limiter: rate.NewLimiter(every, burst)}
				clients[ip] = c
			}
			c.seen = time.Now()
			allowed := c.limiter.Allow()
			mu.Unlock()

			if !allowed {
				WriteError(w, r, apperr.New(apperr.RateLimited, "rate_limited", "too many requests, try again shortly"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
