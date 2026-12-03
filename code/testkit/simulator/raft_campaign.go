package simulator

import (
	"atlasdb/internal/raft"
	raftlog "atlasdb/internal/raft/log"
)

// Observation accompanies the triggering event. Retain evidence collected before
// log truncation so the campaign can compare logical prefixes after a snapshot.
type Observation struct {
	Event   Event
	Replica raft.NodeID
	State   raft.State
	Applied []raftlog.Entry
}

type Campaign struct {
	Run          Run
	Observations []Observation
}

func RunRaftCampaign(seed int64, maxSteps int) (Campaign, error) {
	panic("TODO: drive three replicas with scheduled faults and record the evidence")
}

func CheckElectionSafety(c Campaign) error {
	panic("TODO: compare elected leaders within each term")
}

func CheckLogMatching(c Campaign) error {
	panic("TODO: check that matching index and term imply matching log prefixes")
}

func CheckCommittedPrefix(c Campaign) error {
	panic("TODO: check preservation of every previously committed prefix")
}

func CheckStateMachineAgreement(c Campaign) error {
	panic("TODO: compare commands applied at the same index across replicas")
}
