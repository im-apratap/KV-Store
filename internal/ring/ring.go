// Package ring will implement consistent hashing across cluster nodes in Phase 2.
//
// Design theory:
//   - Hash space: 32-bit or 64-bit unsigned integer circle computed with FNV-1a.
//   - Virtual nodes (vnodes): each physical node is placed at V distinct points
//     on the ring (e.g., hash("nodeID#i")) to smooth load skew and keep key
//     movement near 1/N when a node joins or leaves.
//   - Lookup: sort vnode tokens in a slice and locate the first token >= hash(key)
//     via binary search (O(log(N*V))), wrapping around to index 0 past the max token.
//   - Preference list (Phase 3): walk clockwise from Lookup(key) skipping duplicate
//     physical nodes to yield N distinct replicas for quorum replication.
package ring

// Ring maps keys to owning cluster nodes using consistent hashing.
type Ring struct{}

// New returns a consistent hash ring configured with vnodesPerNode virtual nodes.
func New(vnodesPerNode int) *Ring {
	panic("TODO(phase2): implement consistent hash ring initialization")
}

// AddNode inserts a physical node and its virtual nodes into the ring.
func (r *Ring) AddNode(nodeID string) {
	panic("TODO(phase2): implement Ring.AddNode with FNV-1a virtual nodes")
}

// RemoveNode removes a physical node and all of its virtual nodes from the ring.
func (r *Ring) RemoveNode(nodeID string) {
	panic("TODO(phase2): implement Ring.RemoveNode")
}

// Lookup returns the physical node ID responsible for key via binary search.
func (r *Ring) Lookup(key string) string {
	panic("TODO(phase2): implement Ring.Lookup via binary search over sorted vnodes")
}
