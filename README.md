# ringkv

A distributed key-value store built from scratch in pure Go (zero external dependencies), inspired by [Amazon Dynamo (SOSP '07)](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf) — progressing from a durable single-node WAL-backed engine to consistent hashing, quorum replication, and a fault-tolerant cluster.

## Status

| Phase | Scope | Status |
| :--- | :--- | :---: |
| **Phase 1** | Single-node store: TCP server, in-memory map, WAL crash recovery, tests, benchmark client | ✅ |
| **Phase 2** | Consistent hashing ring (FNV-1a + vnodes) & coordinator routing | ⬜ |
| **Phase 3** | Replication (`N=3`), quorums (`W=2`, `R=2`), heartbeats, read repair | ⬜ |
| **Phase 4** | 5-node Docker Compose cluster, fault-injection script, `p50`/`p99` benchmark table | ⬜ |

## Architecture (Phase 1)

```text
  Client (nc / bench)
         │
         │  line-based TCP (PING / SET / GET / DEL)
         ▼
  ┌──────────────────────────┐
  │  internal/server         │  1 goroutine per connection
  │  (TODO(phase2): route    │
  │   via ring.Lookup(key))  │
  └────────────┬─────────────┘
               │
               ▼
  ┌──────────────────────────┐
  │  internal/store          │  map[string]string + sync.RWMutex
  │  WAL-before-memory rule  │
  └──────┬──────────▲────────┘
         │ Append   │ Replay on
         │ + fsync  │ startup
         ▼          │
  ┌──────────────────────────┐
  │  internal/wal            │  append-only file (O_APPEND + fsync)
  │  data/node1.wal          │  "SET <k> <v...>" / "DEL <k>"
  └──────────────────────────┘
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the full design and planned Phase 2/3 diagrams.

## TCP Protocol

Plain-text, newline-delimited (`\n`). Each request receives a single-line response flushed immediately.

| Request | Response | Notes |
| :--- | :--- | :--- |
| `PING` | `PONG` | Liveness check (reused for Phase-3 heartbeats) |
| `SET <key> <value>` | `OK` | Value may contain spaces; persisted to WAL before memory update |
| `GET <key>` | `<value>` or `NOT_FOUND` | Served from in-memory map under `RLock` |
| `DEL <key>` | `OK` | Persists tombstone record to WAL before deleting from memory |
| Anything else | `ERR <message>` | Empty, unknown, or malformed command |

## Quickstart

Requires **Go 1.21+** (pure standard library — no `go.sum`, no downloads).

### Run unit tests & vet

```bash
make vet
make test
```

### Start a node

```bash
make run
# or directly:
go run ./cmd/ringkv -addr :7001 -data data/node1.wal
```

### Talk to it with `nc`

```bash
printf 'PING\nSET greeting hello world\nGET greeting\nDEL greeting\nGET greeting\nFOO\n' | nc 127.0.0.1 7001
```

Expected output:

```text
PONG
OK
hello world
OK
NOT_FOUND
ERR unknown command: FOO
```

### Crash-recovery demo

```bash
# 1. Start the server in the background
go run ./cmd/ringkv -addr :7001 -data data/demo.wal &
PID=$!

# 2. Write a key and kill -9 the process (simulating a sudden crash)
printf 'SET persist survived crash\n' | nc 127.0.0.1 7001
kill -9 $PID

# 3. Restart pointing at the same WAL file and verify recovery
go run ./cmd/ringkv -addr :7001 -data data/demo.wal &
PID=$!
# logs: recovered 1 key(s)
printf 'GET persist\n' | nc 127.0.0.1 7001
# prints: survived crash
kill $PID
```

### Run the benchmark client

With a node running on `:7001`:

```bash
make bench
# or customize load:
go run ./cmd/bench -addr 127.0.0.1:7001 -workers 8 -ops 5000 -keyspace 1000
```

## Roadmap → Skills Mapping

| Phase | Deliverable | Distributed-Systems / OS Concepts |
| :--- | :--- | :--- |
| Phase 1 | TCP server, WAL + recovery, tests, bench | **write-ahead log**, **OS fundamentals** (`O_APPEND`, `fsync`, TCP sockets, goroutines, `sync.RWMutex`), **durable storage** |
| Phase 2 | Consistent hash ring & coordinator routing | **consistent hashing**, virtual nodes, binary search, **scalable** partitioning, request forwarding |
| Phase 3 | `N=3`, `W=2`/`R=2` quorums, heartbeats, read repair | **distributed storage**, **quorum** intersection (`R + W > N`), **fault-tolerant** replication, failure detection, eventual consistency |
| Phase 4 | 5-node Docker Compose cluster, chaos script, latency table | fault injection, tail latency (`p50`/`p99`), cluster operations, observability |

See [docs/MILESTONES.md](docs/MILESTONES.md) for checkbox tasks, acceptance criteria, and the suggested 4–6 week schedule.

## Design Decisions & Trade-offs

- **WAL-before-memory rule (`fsync` per write):** Every `SET` and `DEL` holds `store.mu.Lock()`, writes to the OS file in `O_APPEND` mode, and calls `fsync` *before* mutating the in-memory map. This guarantees memory never leads disk and log order matches memory order even under concurrent writes. The trade-off is write throughput bound by storage `fsync` latency (group commit is a natural future optimization).
- **Line-based TCP protocol:** Choosing a human-readable, newline-delimited protocol over binary framing (e.g., protobuf/gRPC) makes debugging trivial with `nc`, keeps the server zero-dependency, and simplifies inspecting WAL lines (`SET <k> <v...>`, `DEL <k>`). The trade-off is higher parsing/bandwidth overhead and disallowing embedded CR/LF in keys and values.
- **Skipping malformed/torn trailing records on replay:** Without length prefixes or CRC32 checksums in Phase 1, recovery validates record syntax and skips torn lines such as `SET key` with no value. Checksummed binary frames would detect bit-rot and truncated values too, at the cost of complexity deferred beyond Phase 1.
- **Pure Go standard library:** Eliminating third-party dependencies keeps builds instant and demonstrates first-principles mastery of networking, concurrency, and disk durability.

## References

- DeCandia et al., [*Dynamo: Amazon's Highly Available Key-value Store*](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf), SOSP '07.
- Karger et al., [*Consistent Hashing and Random Trees: Distributed Caching Protocols for Relieving Hot Spots on the World Wide Web*](https://dl.acm.org/doi/10.1145/258533.258660), STOC '97.
- Ongaro & Ousterhout, [*In Search of an Understandable Consensus Algorithm (Raft)*](https://raft.github.io/raft.pdf), USENIX ATC '14.
