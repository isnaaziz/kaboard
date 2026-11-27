---
name: kaboard-backend
description: Architecture, layering and clean-code rules for the Kaboard Go backend (cmd/, internal/). Use whenever adding, changing, reviewing or refactoring any Go code in Kaboard, including a new API endpoint, a Kafka admin feature, a struct or DTO, an error, a route, an audit action, caching, or a test, even for a one-line fix, so the backend keeps one consistent pattern.
---

# Kaboard backend

Go, chi, franz-go (`kgo` + `kadm`). The state is JSON files under `data/`, with secrets sealed by `internal/secret`. No database and no ORM.

## Layers

```
cmd/kaboard            wiring only: config, open stores, build the Registry, start the api.Server
internal/api           HTTP: routes, middleware, thin handlers, error → status mapping
internal/kafka         domain: Cluster wraps kadm/kgo, Registry, monitor, caches
internal/auth          users, sessions, roles, rate limiting
internal/store         JSON persistence for clusters and users
internal/audit         append-only audit log
internal/schema        Schema Registry client
internal/serde         payload encode/decode
internal/filter        message filter expressions
internal/secret        encryption at rest
internal/model         every data struct that crosses a package or the wire
```

Dependencies point down only. `api` → `kafka`, `auth`, `store`, `audit` → `model`. `model` imports nothing from `internal/`. Never import `api` from anywhere else, and never call `kadm` or `kgo` from `api`.

## internal/model

- Every struct that is a request body, a response body, or a persisted record lives here. Split files by domain: `cluster.go`, `topic.go`, `group.go`, `message.go`, `health.go`, `security.go`, `user.go`.
- Data only: fields plus JSON tags (camelCase, `omitempty` for optional). Methods are allowed only when they are pure and need nothing but the struct (`Role.Allows`, `Principal.Can`, `ClusterConfig.Masked`).
- Anything that needs a client, I/O, or another package's internals becomes a function in the owning package instead: `serde.Value(p)`, `kafka.toRecord(topic, pr)`.
- Names are unique across the whole model. Prefix by domain when a name would clash: `KafkaUser` vs `Principal` (Kaboard sign-in), `ClusterConfig` (stored) vs `kafka.Cluster` (live client), `AuditEntry`.
- Keep in the owning package (not `model`): structs with behavior or locks (`Cluster`, `Registry`, `monitor`, `memo`, `Service`, `Store`, `Log`), unexported helper types (`sample`, `logSizes`), error types, and requests that hold compiled values (`kafka.BrowseRequest`, which carries `*filter.Filter`).
- The JSON shape is the contract with `web/src/api.ts`. Renaming a Go type is free. Changing a JSON tag means changing `api.ts` in the same change.

## internal/kafka

- One file per domain: `topics.go`, `groups.go`, `principals.go`, `browse.go`, `produce.go`, `monitor.go`, `disks.go`, `cluster.go`, `cache.go`, `errors.go`.
- Public API is methods on `*Cluster` that take `ctx` first and return `model` types: `func (c *Cluster) Topics(ctx context.Context) ([]model.TopicSummary, error)`.
- Validate input at the top and return `fmt.Errorf("%w: …", ErrInvalid)`. Use `ErrNotFound` or `ErrConflict` the same way. Wrap broker error codes with `wrap(err, msg)` and convert per-item results (`resp.Err`) to errors. Never swallow them.
- Read paths that many users poll go through a `memo[T]` on `Cluster` (TTL plus a lock, so concurrent callers share one fetch). Any mutation that changes that data calls the matching `xxxChanged()` invalidator with `defer` on its first line.
- Reuse the monitor's samples when they are fresh instead of asking Kafka twice (`monitor.recentGroups`).
- Every broker call is bounded: `admin.SetTimeoutMillis` plus the request ctx from `api`. Never start a goroutine without a ctx that can stop it.
- Design for clusters with tens of thousands of partitions and hundreds of millions of messages:
  - Count messages from offsets (end − start), never by reading them.
  - Heavy work is capped per cluster. Filtered scans go through `ReserveScan` (a `maxConcurrentScans` slot); when it is full, return `ErrBusy`, which maps to 429. Keep `maxScan` in `api/stream.go` at 2M or less.
  - Background sampling adapts to cost: the monitor waits `nextInterval(tickDuration)`, which is between 5s and 60s, and stops after `idleAfter` without readers.
  - Time series use the fixed-size `ring[T]`. Never append and trim slices on a hot path. Keep per-topic history (`topicHistory`) shorter than the cluster history.

## internal/api

- Handlers are grouped one file per resource: `clusters.go`, `topics.go`, `groups.go`, `kafka_users.go`, `auth.go`, `stream.go`.
- A cluster handler is an `action`: `func(ctx, *kafka.Cluster, *http.Request) (any, error)`. It decodes with `decode[model.X](r)`, calls `annotate(r, target, detail)` for the audit, calls one `Cluster` method, and returns. No business logic, no loops over Kafka data.
- Register it with `s.do(status, fn)` in `server.go`. Authorization lives on the route (`requireRole(auth.RoleX)` or `requireAdmin`), never inside the handler. The read-only cluster guard is middleware, so do not repeat it.
- Every mutating route gets an entry in the `actions` map in `middleware.go` (`"METHOD /api/pattern": "Human label"`). If the route has a new URL param that names the target, add it to the target list in `recordAudit`.
- Error to status mapping happens only in `Server.fail`, via `errors.Is` on the sentinel errors. Handlers never write status codes themselves.
- Never put secrets (passwords, keys) in `annotate` detail or logs.
- Responses go through `middleware.Compress` for the `compressible` content types. SSE (`text/event-stream`) is deliberately not compressed, so streams flush immediately.

## Clean code

- No comments. Names carry the meaning. If the code needs a comment, rename or extract until it does not.
- Small functions with one job. Early returns, no `else` after `return`.
- Keep values in the form the library gives (`kadm` results, `time.Time`) until the edge where you map to `model`.
- No new dependency for something the standard library, `kadm` or existing code already does.
- `gofmt` plus `goimports -local kaboard` (stdlib, third-party and `kaboard/...` in three groups).

## Adding a feature (checklist)

1. Types in `internal/model/<domain>.go`.
2. A `*Cluster` method in `internal/kafka/<domain>.go`, with validation, sentinel errors, and cache invalidation if it mutates.
3. An `action` in `internal/api/<resource>.go`.
4. A route with its role in `server.go`, plus an `actions` entry in `middleware.go`.
5. Types and calls in `web/src/api.ts`, then the page (follow the `kaboard-ui` skill).
6. A table-driven test for any new non-trivial logic (validation, merging, parsing, caching), in the same package as `_test.go`.
7. Run `go build ./... && go vet ./... && go test -race ./...` and `npm run build` in `web/`.
