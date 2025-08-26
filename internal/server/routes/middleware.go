package routes

import (
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

func Logger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &respWriter{ResponseWriter: w, code: 200}
			next.ServeHTTP(ww, r)
			slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", ww.code, "t", time.Since(start).String())
		})
	}
}

type respWriter struct {
	http.ResponseWriter
	code int
}

func (w *respWriter) WriteHeader(statusCode int) {
	w.code = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

var (
	limiters = make(map[string]*rate.Limiter)
	mu       sync.Mutex
	r        = rate.Every(50 * time.Millisecond)
	burst    = 10
)

func RateLimiter() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ip, _, _ := net.SplitHostPort(req.RemoteAddr)
			mu.Lock()
			lim, ok := limiters[ip]
			if !ok {
				lim = rate.NewLimiter(r, burst)
				limiters[ip] = lim
			}
			mu.Unlock()
			if !lim.Allow() {
				http.Error(w, "rate limit", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, req)
		})
	}
}
