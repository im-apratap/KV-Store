// Package replica will implement Dynamo-style quorum replication in Phase 3.
//
// Design theory:
//   - Replication factor N=3: each key is stored on the first N distinct physical
//     nodes clockwise from hash(key) on the consistent hash ring (preference list).
//   - Tunable quorums W=2, R=2: writes succeed once W replicas acknowledge; reads
//     wait for R replicas to respond and return the newest version (highest logical
//     version/timestamp).
//   - Quorum intersection rule: R + W > N (2 + 2 > 3) guarantees every read quorum
//     overlaps with every write quorum on at least one node, preventing stale reads
//     after an acknowledged write even if one replica is down.
//   - Read repair: when a read observes divergent versions across the R (or N)
//     replicas, the coordinator asynchronously pushes the newest version to stale
//     replicas so they converge without blocking the client.
package replica

// Config holds replication and quorum parameters (defaults: N=3, W=2, R=2).
type Config struct {
	N int
	W int
	R int
}

// Coordinator fans out writes and reads to replica nodes and enforces quorums.
type Coordinator struct{}

// New returns a replication Coordinator enforcing cfg.
func New(cfg Config) *Coordinator {
	panic("TODO(phase3): implement quorum replication coordinator")
}

// ReplicateWrite sends a write to N replicas and succeeds once W acknowledge.
func (c *Coordinator) ReplicateWrite(key, value string) error {
	panic("TODO(phase3): implement W=2 quorum write across N=3 replicas")
}

// ReplicateRead queries replicas for key, waits for R responses, and triggers
// asynchronous read repair for any stale replica.
func (c *Coordinator) ReplicateRead(key string) (value string, found bool, err error) {
	panic("TODO(phase3): implement R=2 quorum read with read repair")
}
