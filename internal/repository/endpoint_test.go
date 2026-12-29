package repository

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"webhooklab/internal/model"
)

func TestMemoryEndpointRepositoryCRUD(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryEndpointRepository()

	// Empty list must be a non-nil slice so JSON marshals to [].
	initial, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("unexpected list error: %v", err)
	}
	if initial == nil || len(initial) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", initial)
	}

	expiry := time.Now().Add(2 * time.Hour)
	ep1, _, err := model.NewEndpoint("First", &expiry)
	if err != nil {
		t.Fatalf("unexpected NewEndpoint error: %v", err)
	}
	if err := repo.Create(ctx, ep1); err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	// Mutating the caller's pointer must not affect stored state.
	*ep1.ExpiresAt = ep1.ExpiresAt.Add(24 * time.Hour)

	got, err := repo.GetByID(ctx, ep1.ID)
	if err != nil {
		t.Fatalf("unexpected get error: %v", err)
	}
	if !got.ExpiresAt.Equal(expiry.UTC()) {
		t.Errorf("stored ExpiresAt was mutated externally: got %v, want %v", got.ExpiresAt, expiry.UTC())
	}

	// Create a second endpoint slightly later so sorting can be asserted.
	ep2, _, err := model.NewEndpoint("Second", nil)
	if err != nil {
		t.Fatalf("unexpected NewEndpoint error: %v", err)
	}
	ep2.CreatedAt = ep1.CreatedAt.Add(time.Second)
	if err := repo.Create(ctx, ep2); err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("unexpected list error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(list))
	}
	if list[0].ID != ep2.ID || list[1].ID != ep1.ID {
		t.Errorf("expected newest-first order [%s, %s], got [%s, %s]", ep2.ID, ep1.ID, list[0].ID, list[1].ID)
	}

	if err := repo.Delete(ctx, ep1.ID); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}
	if _, err := repo.GetByID(ctx, ep1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	if err := repo.Delete(ctx, ep1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound deleting missing endpoint, got %v", err)
	}
}

func TestMemoryEndpointRepositoryConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryEndpointRepository()

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			ep, _, err := model.NewEndpoint("Concurrent", nil)
			if err != nil {
				t.Errorf("NewEndpoint error: %v", err)
				return
			}
			if err := repo.Create(ctx, ep); err != nil {
				t.Errorf("Create error: %v", err)
				return
			}
			if _, err := repo.List(ctx); err != nil {
				t.Errorf("List error: %v", err)
				return
			}
			if _, err := repo.GetByID(ctx, ep.ID); err != nil {
				t.Errorf("GetByID error: %v", err)
			}
		}()
	}
	wg.Wait()

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(list) != workers {
		t.Fatalf("expected %d endpoints, got %d", workers, len(list))
	}
}
