# Milestones & Roadmap

Suggested pace: **4–6 weeks** (roughly 1–1.5 weeks per phase, leaving buffer for testing and write-ups).

---

## Phase 1 — Single-Node Durable Store (Week 1)

Goal: Build a crash-safe, single-node key-value engine using only the Go standard library.

- [x] Initialize module (`github.com/im-apratap/ringkv`, Go 1.21+, zero external deps) and `.gitignore`
- [x] Implement append-only write-ahead log (`internal/wal`) with mutex protection, `fsync` per append, and replay
- [x] Implement in-memory store (`internal/store`) enforcing WAL-before-memory writes and skipping malformed/torn records on replay
- [x] Implement line-based TCP server (`internal/server`) with one goroutine per connection and `TODO(phase2)` routing hook
- [x] Implement node entrypoint (`cmd/ringkv`) with `-addr` / `-data` flags and recovery count logging
- [x] Implement concurrent benchmark client (`cmd/bench`) reporting throughput and `p50`/`p95`/`p99`
- [x] Add Phase 2/3 design stubs (`internal/ring`, `internal/replica`, `internal/health`)
- [x] Write unit tests for CRUD, values with spaces, crash recovery, and torn-record skipping
- [x] Write `README.md`, `docs/MILESTONES.md`, and `docs/ARCHITECTURE.md`

### Acceptance Criteria (Phase 1)

1. `go vet ./...` passes with no issues.
2. `go test ./...` passes completely.
3. `go build ./...` succeeds (including all Phase 2/3 stubs).
4. TCP smoke test returns expected replies for `PING`, `SET` (with spaces), `GET`, `DEL`, and unknown commands; after killing and restarting the node on the same WAL path, earlier committed keys recover.
5. `go run ./cmd/bench` prints ops, errors, elapsed, throughput (`ops/s`), `p50`, `p95`, and `p99`.

---

## Phase 2 — Consistent Hashing & Coordinator Routing (Weeks 2–3)

Goal: Partition the keyspace across multiple nodes with minimal key remapping on topology changes.

- [ ] Implement FNV-1a consistent hash circle with configurable virtual nodes (`internal/ring`)
- [ ] Implement `AddNode`, `RemoveNode`, and binary-search `Lookup(key)`
- [ ] Add cluster peer flags/config to `cmd/ringkv`
- [ ] Replace `TODO(phase2)` in `internal/server` to route non-local keys over TCP to the owning node (with connection reuse/timeouts)
- [ ] Write ring distribution and node-addition tests

### Acceptance Criteria (Phase 2)

1. Deterministic test across a large keyset (e.g., 10,000 keys) proves adding a 4th node remaps **< 35%** of keys.
2. Multi-node local test confirms any node can serve `SET`/`GET`/`DEL` for keys owned by any other node via coordinator forwarding.
3. All Phase 1 tests continue to pass.

---

## Phase 3 — Replication, Quorums, Heartbeats & Read Repair (Weeks 4–5)

Goal: Eliminate single points of failure with Dynamo-style replication and tunable quorums.

- [ ] Extend ring with `PreferenceList(key, n)` returning `N` distinct physical nodes clockwise
- [ ] Add logical version/timestamp metadata to records so conflicting reads resolve deterministically
- [ ] Implement `internal/replica` with `N=3`, `W=2`, `R=2` (`R + W > N`) coordinator fan-out
- [ ] Implement asynchronous read repair for stale replicas observed during quorum reads
- [ ] Implement `internal/health` with 1s `PING` heartbeats marking peers `DEAD` after 3 missed beats (and promoting back on recovery)
- [ ] Integrate health status into coordinator routing so dead replicas are skipped without stalling

### Acceptance Criteria (Phase 3)

1. Automated fault test runs concurrent writes/reads against a 3+ node cluster, sends `kill -9` to a node under load, and proves **zero lost acknowledged writes**.
2. Restarted/stale node converges to the latest value via read repair after subsequent reads.
3. Heartbeat test confirms peer transitions to `DEAD` after 3 missed 1s probes and returns to `ALIVE` when reachable again.

---

## Phase 4 — Cluster Packaging, Fault Injection & Benchmarks (Week 6)

Goal: Package a reproducible multi-node deployment with chaos testing and documented latency measurements.

- [ ] Add `Dockerfile` and 5-node `docker-compose.yml` cluster configuration
- [ ] Add fault-injection script (kill/restart/pause nodes under load and verify invariants)
- [ ] Capture repeatable benchmark runs (single-node vs 5-node quorum, healthy vs degraded node)
- [ ] Publish `p50` / `p95` / `p99` latency and throughput table in `README.md`
- [ ] Final polish: architecture diagrams, trade-offs retrospective, demo walkthrough

### Acceptance Criteria (Phase 4)

1. `docker compose up` brings up a healthy 5-node ringkv cluster with persistent per-node WAL volumes.
2. Fault-injection script completes with zero lost acknowledged writes and reports recovery time.
3. `README.md` includes a reproducible benchmark table with `p50` and `p99` latencies and exact commands used.
