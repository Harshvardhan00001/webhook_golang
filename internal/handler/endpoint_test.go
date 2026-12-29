package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"webhooklab/internal/model"
	"webhooklab/internal/repository"
	"webhooklab/internal/service"
)

func newTestRouter() http.Handler {
	repo := repository.NewMemoryEndpointRepository()
	svc := service.NewEndpointService(repo)
	return NewRouter(NewEndpointHandler(svc))
}

func TestEndpointCRUDLifecycle(t *testing.T) {
	router := newTestRouter()

	// 1. Empty list returns [] (not null)
	listReq := httptest.NewRequest(http.MethodGet, "/api/endpoints", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on initial list, got %d", listRec.Code)
	}
	if got := strings.TrimSpace(listRec.Body.String()); got != "[]" {
		t.Fatalf("expected empty JSON array [], got %q", got)
	}

	// 2. Create endpoint
	expiry := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	payload := `{"name":"Stripe Prod","expires_at":"` + expiry + `"}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/endpoints", bytes.NewBufferString(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create, got %d: %s", createRec.Code, createRec.Body.String())
	}
	if strings.Contains(createRec.Body.String(), "secret_hash") {
		t.Fatalf("create response leaked secret_hash: %s", createRec.Body.String())
	}

	var created model.CreateEndpointResponse
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode create response: %v", err)
	}
	if !model.IsValidUUID(created.ID) {
		t.Fatalf("expected valid UUID, got %q", created.ID)
	}
	if created.Name != "Stripe Prod" {
		t.Errorf("expected name %q, got %q", "Stripe Prod", created.Name)
	}
	if created.Secret == "" {
		t.Error("expected one-time plaintext secret on creation")
	}

	// 3. Get by ID must NOT include plaintext secret or secret_hash
	getReq := httptest.NewRequest(http.MethodGet, "/api/endpoints/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on get, got %d: %s", getRec.Code, getRec.Body.String())
	}
	if strings.Contains(getRec.Body.String(), created.Secret) || strings.Contains(getRec.Body.String(), "secret_hash") {
		t.Fatalf("get response leaked secret data: %s", getRec.Body.String())
	}

	// 4. List contains the created endpoint
	listReq = httptest.NewRequest(http.MethodGet, "/api/endpoints", nil)
	listRec = httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)

	var listed []model.Endpoint
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("failed to decode list response: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("expected listed endpoint %s, got %#v", created.ID, listed)
	}

	// 5. Delete endpoint returns 204
	delReq := httptest.NewRequest(http.MethodDelete, "/api/endpoints/"+created.ID, nil)
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)

	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete, got %d", delRec.Code)
	}

	// 6. Get after delete returns 404
	getAfterDelRec := httptest.NewRecorder()
	router.ServeHTTP(getAfterDelRec, httptest.NewRequest(http.MethodGet, "/api/endpoints/"+created.ID, nil))
	if getAfterDelRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", getAfterDelRec.Code)
	}
}

func TestEndpointErrorCases(t *testing.T) {
	router := newTestRouter()
	missingID := "550e8400-e29b-41d4-a716-446655440000"

	tests := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
	}{
		{name: "malformed json", method: http.MethodPost, target: "/api/endpoints", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "unknown field", method: http.MethodPost, target: "/api/endpoints", body: `{"name":"ok","id":"spoof"}`, wantStatus: http.StatusBadRequest},
		{name: "trailing json", method: http.MethodPost, target: "/api/endpoints", body: `{"name":"ok"}{"extra":1}`, wantStatus: http.StatusBadRequest},
		{name: "empty name", method: http.MethodPost, target: "/api/endpoints", body: `{"name":"   "}`, wantStatus: http.StatusBadRequest},
		{name: "invalid uuid on get", method: http.MethodGet, target: "/api/endpoints/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "invalid uuid on delete", method: http.MethodDelete, target: "/api/endpoints/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "missing endpoint on get", method: http.MethodGet, target: "/api/endpoints/" + missingID, wantStatus: http.StatusNotFound},
		{name: "missing endpoint on delete", method: http.MethodDelete, target: "/api/endpoints/" + missingID, wantStatus: http.StatusNotFound},
		{name: "oversized body", method: http.MethodPost, target: "/api/endpoints", body: `{"name":"` + strings.Repeat("a", maxCreateEndpointBodyBytes) + `"}`, wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("expected Content-Type application/json, got %q", got)
			}
		})
	}
}
