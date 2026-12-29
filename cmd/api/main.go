// WebhookLab API server entry point.
// Run with: go run ./cmd/api
package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"webhooklab/internal/handler"
	"webhooklab/internal/repository"
	"webhooklab/internal/service"
)

const serverAddr = ":8080"

func newServer(addr string) *http.Server {
	endpointRepo := repository.NewMemoryEndpointRepository()
	endpointSvc := service.NewEndpointService(endpointRepo)
	endpointHandler := handler.NewEndpointHandler(endpointSvc)

	// Always configure explicit timeouts on http.Server instead of using bare
	// http.ListenAndServe, which has no timeouts and is vulnerable to slow clients.
	return &http.Server{
		Addr:              addr,
		Handler:           handler.NewRouter(endpointHandler),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func main() {
	srv := newServer(serverAddr)

	log.Printf("WebhookLab API listening on http://localhost%s", serverAddr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed: %v", err)
	}
}
