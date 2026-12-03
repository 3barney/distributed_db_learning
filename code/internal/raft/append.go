package raft

import "atlasdb/internal/raft/replication"

func (n *Node) ReplicateTo(peer NodeID) error {
	panic("TODO: prepare an append or heartbeat for a follower")
}

func (n *Node) HandleAppend(request replication.AppendEntries) (replication.AppendReply, error) {
	panic("TODO: check predecessor and term, reconcile entries, and prepare a reply")
}

func (n *Node) HandleAppendReply(from NodeID, request replication.AppendEntries, reply replication.AppendReply) error {
	panic("TODO: interpret the reply in the context of the original append request")
}
