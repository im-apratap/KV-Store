# Architecture

## Phase 1: Single-Node Engine (Implemented)

A single `ringkv` process accepts concurrent TCP clients, serializes mutations through a mutex-guarded write-ahead log, and serves reads directly from memory.

### Request Path & Crash-Recovery Replay Path

```text
  Write / Read Path:
  ┌────────────┐   TCP line    ┌──────────────────┐
  │  Client    │──────────────▶│ internal/server  │  1 goroutine / conn
  │ (nc/bench) │◀──────────────│ dispatch(line)   │  TODO(phase2): ring hook
  └────────────┘   flush \n    └────────┬─────────┘
                                        │ Set / Get / Del
                                        ▼
                               ┌──────────────────┐
                               │ internal/store   │  sync.RWMutex
                               │ data map[k]v     │  Lock on write, RLock on read
                               └────┬────────▲────┘
                 (1) Append + fsync │        │ (2) mutate map after fsync
                                    ▼        │
                               ┌──────────────────┐
                               │ internal/wal     │  os.O_CREATE|O_RDWR|O_APPEND
                               │ data/node1.wal   │  "SET <k> <v...>\n"
                               └────────┬─────────┘  "DEL <k>\n"
                                        │
  Startup Recovery / Replay Path:       │
                                        ▼
       wal.Open(path) ──▶ wal.Replay(apply) ──▶ store.applyRecord(rec)
                          (Seek 0 → EOF)        skips malformed/torn lines
                                                rebuilds map before Listen()
```

Note the strict ordering on `Set`/`Del`:
1. Acquire `store.mu.Lock()`.
2. Append record + `\n` to WAL and invoke `fsync(2)`.
3. Return immediately on error without touching `store.data`.
4. Only after `fsync` succeeds, update `store.data` and release `store.mu.Unlock()`.

---

## Phase 2: Consistent Hashing & Coordinator Routing (Planned)

Any node can act as the **coordinator** for a client request. Before touching its local store, the server hashes the key on an FNV-1a ring with virtual nodes (binary search in `O(log(N * V))`) and forwards the request if another physical node owns the key.

```text
                         Consistent Hash Ring (FNV-1a + vnodes)
                                  [Node A v1]
                                .-'         '-.
                         [Node C v2]        [Node B v1]
                             |                   |
                             |   hash(key) ──▶   |  binary search clockwise
                             |                   |
                         [Node B v2]        [Node A v2]
                                '-.         .-'
                                  [Node C v1]

  Client ──▶ Node A (coordinator)
                ├── local owner  ──▶ Node A local store + WAL
                └── remote owner ──▶ TCP forward to Node B ──▶ relay reply
```

---

## Phase 3: Replication, Quorums & Read Repair (Planned)

Each key replicates to the first `N=3` distinct physical nodes clockwise from `hash(key)` (its preference list). A heartbeat monitor probes peers every `1s` and marks a peer `DEAD` after `3` consecutive missed probes.

```text
  Client ──▶ Coordinator (N=3, W=2, R=2;  R + W > N)
                │
                ├─── write/read ───▶ Replica 1 (primary)   [ACK / v2]
                ├─── write/read ───▶ Replica 2 (successor) [ACK / v2]   ◄── quorum met (2/3)
                └─── write/read ───▶ Replica 3 (successor) [stale v1 or down]
                                         ▲
                                         └── async read repair pushes v2
                                             (health monitor probes PING every 1s;
                                              DEAD after 3 missed beats)
```

---

## Design Invariants

1. **Memory never leads disk:** A mutation is never visible in `store.data` (or acknowledged to a client) until its WAL record has been written and `fsync`'d.
2. **WAL order equals memory order:** Holding `store.mu.Lock()` across both `wal.Append` and the map mutation guarantees concurrent writers are applied to disk and memory in the exact same sequence.
3. **Replay is idempotent:** Replaying the same WAL from offset `0` onto an empty map yields the exact same key-value state every time (`SET` overwrites, `DEL` deletes even if absent, malformed/torn lines are skipped).
4. **Recovery precedes serving:** `store.Open(wal)` finishes full replay before `net.Listen` begins accepting connections, so clients never observe a partially recovered node.
5. **Quorum intersection (Phase 3):** Enforcing `R + W > N` (`2 + 2 > 3`) guarantees every read quorum shares at least one replica with every write quorum.

## References

- DeCandia et al., [*Dynamo: Amazon's Highly Available Key-value Store*](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf), SOSP '07 — consistent hashing, virtual nodes, preference lists, `N`/`W`/`R` sloppy quorums, hinted handoff, read repair.
- Karger et al., [*Consistent Hashing and Random Trees*](https://dl.acm.org/doi/10.1145/258533.258660), STOC '97 — minimal key movement (`~K/N`) on node join/leave.
- Ongaro & Ousterhout, [*In Search of an Understandable Consensus Algorithm (Raft)*](https://raft.github.io/raft.pdf), USENIX ATC '14 — contrast between leader-based strong consistency and Dynamo-style leaderless quorums.
