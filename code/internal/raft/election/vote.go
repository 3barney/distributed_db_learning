// Package election defines the vote exchange for one Raft group.
package election

type RequestVote struct {
	Term                      uint64
	CandidateID               string
	LastLogIndex, LastLogTerm uint64
}

type VoteReply struct {
	Term    uint64
	Granted bool
}

type Role uint8

const (
	Follower Role = iota
	Candidate
	Leader
)
