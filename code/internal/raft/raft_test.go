package raft_test

import "testing"

func TestElectionWithDelayedVotes(t *testing.T) {
	t.Skip("TODO: arrange competing campaigns, stale log and vote requests, delayed heartbeats, and loss of the leader")
}

func TestConflictRepairPreservesCommittedPrefix(t *testing.T) {
	t.Skip("TODO: replace a leader with outstanding uncommitted writes and inspect every follower prefix during repair")
}

func TestVoteAndAppendCrashBoundaries(t *testing.T) {
	t.Skip("TODO: restart before and after saving a vote or append and compare recovery with any reply peers received")
}

func TestCommitAndApplyAcrossTerms(t *testing.T) {
	t.Skip("TODO: delay acknowledgments, isolate the leader, replace it, and check index monotonicity and application order")
}

func TestReadAcrossLeaderChange(t *testing.T) {
	t.Skip("TODO: record overlapping writes and reads during failover, including a read started after a completed write")
}

func TestRetryAfterCommitAndLostReply(t *testing.T) {
	t.Skip("TODO: retry a committed CAS at a new leader using the same ID; compare result and effects with a new ID")
}

func TestFollowerCatchupAfterSnapshot(t *testing.T) {
	t.Skip("TODO: isolate a follower beyond compaction, install the snapshot, replicate another write, and retry an old request")
}

func TestDurableApplicationCrashWindows(t *testing.T) {
	t.Skip("TODO: crash after commitment before application, then after application before reply; compare data, apply index, and CAS result")
}

func TestThreeReplicaRelease(t *testing.T) {
	t.Skip("TODO: isolate a minority, confirm majority progress, rejoin the follower, restart, and check acknowledged operation histories")
}
