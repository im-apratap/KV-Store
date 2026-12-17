// Package health will implement peer liveness detection via heartbeats in Phase 3.
//
// Design theory:
//   - Interval: each node sends periodic heartbeat probes (PING) to peers every 1s.
//   - Failure detector: track consecutive missed heartbeats per peer. After 3
//     missed beats (~3s without a PONG), mark the peer DEAD so coordinators skip
//     it immediately instead of blocking on dial timeouts.
//   - Recovery: as soon as a DEAD peer answers a probe with PONG again, reset its
//     missed counter and promote it back to ALIVE.
package health

// Status represents a peer node's liveness state.
type Status int

const (
	// StatusAlive indicates the peer responded to recent heartbeats.
	StatusAlive Status = iota
	// StatusDead indicates the peer missed 3 consecutive 1s heartbeats.
	StatusDead
)

// Monitor periodically probes peers and tracks their liveness status.
type Monitor struct{}

// New returns a heartbeat Monitor probing peers every interval and marking them
// dead after missThreshold consecutive failures (Phase 3 defaults: 1s, 3).
func New(peers []string) *Monitor {
	panic("TODO(phase3): implement 1s heartbeat monitor (DEAD after 3 missed beats)")
}

// IsAlive reports whether peer is currently considered alive.
func (m *Monitor) IsAlive(peer string) bool {
	panic("TODO(phase3): implement peer liveness lookup")
}
