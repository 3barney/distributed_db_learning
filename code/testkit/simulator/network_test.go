package simulator_test

import "testing"

func TestSeededReplay(t *testing.T) {
	t.Skip("TODO: repeat a run with the same initial state, rules, and seed; compare both event histories")
}

func TestDeliveryFaultsAndRestart(t *testing.T) {
	t.Skip("TODO: select messages to delay, drop, and duplicate; partition, restart, heal, and replay a stale read")
}

func TestRaftSafetyAcrossSeeds(t *testing.T) {
	t.Skip("TODO: run hundreds of seeds with elections, partition, snapshot, and restart; report and replay the first failed invariant")
}
