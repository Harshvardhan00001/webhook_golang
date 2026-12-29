# WebhookLab — Progress Log

Development Approach: `Learn → Discuss → Design → Implement → Test → Review`

## Open Decisions (to revisit in upcoming phases)
- **Module path:** Started with `webhooklab` (can be updated later via `go mod edit -module github.com/<handle>/webhooklab`).
- **Next.js dashboard location (Phase 4):** `web/` (monorepo) vs separate repo.
- **PostgreSQL setup (Phase 2):** Local PostgreSQL vs Docker.
- **Receiver HTTP methods (Phase 3):** Start with `POST /webhooks/{id}` then expand to `ANY`, or accept `ANY` from the start.

## Phase 0: Go Foundations

- [x] **Chunk 0.1: Go & Project Fundamentals**
  - Discussed Go vs Node.js, compilation (`go run` / `go build`), packages vs modules, `go.mod`, `go.sum` integrity & immutable versions, and `internal/` compile-time encapsulation.
- [x] **Chunk 0.2: Go Language Basics**
  - Variables/constants, types, functions, structs, pointers, arrays/slices, maps, explicit error handling.
- [x] **Chunk 0.3: Interfaces & Packages**
  - Value vs pointer receivers, exported vs unexported visibility, implicit interfaces, and dependency direction (`handler → service → repository`).
- [x] **Chunk 0.4: HTTP Fundamentals**
  - HTTP requests/responses, methods, headers (`map[string][]string`), status codes, JSON encoding, and `http.HandlerFunc`.

## Phase 1: Project Initialization

- [x] **Chunk 1.1: Initialize Go Project**
  - Initialized `go.mod` (`module webhooklab`) and `cmd/api/main.go`.
- [x] **Chunk 1.2: Build HTTP Server (`net/http`)**
  - Implemented `GET /health` JSON endpoint, explicit `http.Server` timeouts, and `httptest` suite.
- [x] **Chunk 1.3: Introduce Chi Router**
  - Installed `github.com/go-chi/chi/v5` (creating `go.sum`).
  - Separated routing and JSON helpers into `internal/handler/` with `RequestID`, `Logger`, `Recoverer`, and custom JSON `404`/`405` handlers.

## Phase 2: Webhook Endpoint Management

- [x] **Chunk 2.1: Design Data Models**
  - Created `internal/model/endpoint.go` with `Endpoint` (`SecretHash` hidden via `json:"-"`, nullable `*time.Time` `ExpiresAt`), `CreateEndpointRequest`/`Response`, `Validate()`, stdlib `crypto/rand` UUIDv4 (`NewUUID`), `IsValidUUID`, SHA-256 `HashSecret`, and `NewEndpoint`.
  - Added unit tests in `internal/model/endpoint_test.go`.
- [x] **Chunk 2.2: Create Endpoint APIs**
  - Added layered architecture: `internal/repository/endpoint.go` (`EndpointRepository` interface + concurrency-safe `MemoryEndpointRepository`), `internal/service/endpoint.go` (`EndpointService`), and `internal/handler/endpoint.go` (`POST`, `GET`, `GET /{id}`, `DELETE /{id}` under `/api/endpoints`).
  - Mounted routes in `internal/handler/router.go` and wired dependencies in `cmd/api/main.go`.
  - Added repository and HTTP handler tests (`internal/repository/endpoint_test.go`, `internal/handler/endpoint_test.go`).
- [ ] **Chunk 2.3: PostgreSQL Integration** (`pgx` + `golang-migrate`) *(next)*

## Upcoming Phases
- [ ] **Phase 3:** Webhook Receiver (`httptest` suite)
- [ ] **Phase 4:** Request Inspector (Next.js + WebSockets)
- [ ] **Phase 5:** Webhook Replay (with SSRF protections)
- [ ] **Phase 6:** Go Concurrency & Worker Pools
- [ ] **Phase 7:** Failure Simulator
- [ ] **Phase 8:** Load Testing & Analytics
- [ ] **Phase 9:** Production Readiness
