package repository

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"webhooklab/internal/model"
)

// ErrNotFound is returned when a requested endpoint does not exist.
var ErrNotFound = errors.New("endpoint not found")

// EndpointRepository defines persistence operations for webhook endpoints.
// The service layer depends on this interface so PostgreSQL (Chunk 2.3) can
// replace the in-memory store without changing business logic or handlers.
type EndpointRepository interface {
	Create(ctx context.Context, ep model.Endpoint) error
	List(ctx context.Context) ([]model.Endpoint, error)
	GetByID(ctx context.Context, id string) (model.Endpoint, error)
	Delete(ctx context.Context, id string) error
}

// MemoryEndpointRepository is a concurrency-safe in-memory implementation of
// EndpointRepository used until PostgreSQL is connected in Chunk 2.3.
type MemoryEndpointRepository struct {
	mu        sync.RWMutex
	endpoints map[string]model.Endpoint
}

// NewMemoryEndpointRepository creates an empty in-memory endpoint repository.
func NewMemoryEndpointRepository() *MemoryEndpointRepository {
	return &MemoryEndpointRepository{
		endpoints: make(map[string]model.Endpoint),
	}
}

func (r *MemoryEndpointRepository) Create(ctx context.Context, ep model.Endpoint) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.endpoints[ep.ID] = cloneEndpoint(ep)
	return nil
}

func (r *MemoryEndpointRepository) List(ctx context.Context) ([]model.Endpoint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Always allocate a non-nil slice so JSON encodes [] instead of null.
	items := make([]model.Endpoint, 0, len(r.endpoints))
	for _, ep := range r.endpoints {
		items = append(items, cloneEndpoint(ep))
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items, nil
}

func (r *MemoryEndpointRepository) GetByID(ctx context.Context, id string) (model.Endpoint, error) {
	if err := ctx.Err(); err != nil {
		return model.Endpoint{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	ep, ok := r.endpoints[id]
	if !ok {
		return model.Endpoint{}, ErrNotFound
	}
	return cloneEndpoint(ep), nil
}

func (r *MemoryEndpointRepository) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.endpoints[id]; !ok {
		return ErrNotFound
	}
	delete(r.endpoints, id)
	return nil
}

// cloneEndpoint copies pointer fields so callers cannot mutate stored state
// outside the repository lock.
func cloneEndpoint(ep model.Endpoint) model.Endpoint {
	if ep.ExpiresAt != nil {
		t := time.Time(*ep.ExpiresAt)
		ep.ExpiresAt = &t
	}
	return ep
}
