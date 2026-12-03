package raft

import "atlasdb/internal/raft/election"

func (n *Node) Tick(now uint64) error {
	panic("TODO: handle simulated election deadlines and periodic heartbeats")
}

func (n *Node) HandleRequestVote(request election.RequestVote) (election.VoteReply, error) {
	panic("TODO: process the vote request in the applicable term")
}

func (n *Node) HandleVoteReply(from NodeID, request election.RequestVote, reply election.VoteReply) error {
	panic("TODO: process this peer's response to this particular election")
}
