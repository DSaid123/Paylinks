package server

import (
	"net/http"

	"paylinks/internal/server/routes"
	"paylinks/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func New(db *storage.DB) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(routes.Logger())
	r.Use(routes.RateLimiter())
	r.Get("/healthz", routes.Health())
	r.Handle("/metrics", promhttp.Handler())
	r.Mount("/", routes.API(db))
	return r
}
