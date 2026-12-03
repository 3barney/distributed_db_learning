package network

import "testing"

func TestRPCFraming(t *testing.T) {
	t.Skip("TODO: Exercise fragmented and consecutive frames, oversized payloads, malformed lengths, and disconnects.")
}

func TestAmbiguousRPC(t *testing.T) {
	t.Skip("TODO: Drop the connection after a mutation, then retry the same ID and record executions and observations.")
}
