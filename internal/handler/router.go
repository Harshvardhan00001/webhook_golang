package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type healthResponse struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Timestamp time.Time `json:"timestamp"`
}

// NewRouter builds the HTTP router with base middleware and registered routes.
func NewRouter(endpoints *EndpointHandler) *chi.Mux {
	r := chi.NewRouter()

	// Base middleware chain executed in order for every request.
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Custom JSON handlers avoid Chi's plain-text defaults while keeping
	// 404 and 405 strictly separated (fixing the ServeMux "/" pitfall).
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "route not found"})
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
	})

	r.Get("/health", healthHandler)

	r.Route("/api/endpoints", func(r chi.Router) {
		r.Post("/", endpoints.Create)
		r.Get("/", endpoints.List)
		r.Get("/{id}", endpoints.GetByID)
		r.Delete("/{id}", endpoints.Delete)
	})

	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:    "ok",
		Service:   "webhooklab",
		Timestamp: time.Now().UTC(),
	})
}
