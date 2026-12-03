package testkit

import "testing"

func TestIndependentGroups(t *testing.T) {
	t.Skip("TODO: Week 41: stop a node, inspect the affected groups and verify independent progress")
}

func TestShardedRelease(t *testing.T) {
	t.Skip("TODO: Week 44: run six processes and four shards, fail one replica, restart and migrate, then reconcile acknowledged writes")
}

func TestSlowFollower(t *testing.T) {
	t.Skip("TODO: Week 45: compare normal operation with one delayed follower using correlated events and latency observations")
}

func TestClusterRestore(t *testing.T) {
	t.Skip("TODO: Week 47: restore all shard backups and compare logical values at the captured per-shard positions")
}

func TestOperationalFailures(t *testing.T) {
	t.Skip("TODO: Week 48: reject unauthorized admin calls and oversized frames, simulate disk full, drain, then restart")
}

func TestFaultedHistories(t *testing.T) {
	t.Skip("TODO: Week 49: record concurrent calls through a partition, node restart and leader change, then check the history")
}

func TestFinalRelease(t *testing.T) {
	t.Skip("TODO: Week 52: replay the release demonstration against the packaged binary and verify acknowledged data across failover and cutover")
}
