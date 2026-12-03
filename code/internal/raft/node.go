// Package raft contains the starter for a single three-replica consensus group.
package raft

import (
	"atlasdb/internal/raft/election"
	raftlog "atlasdb/internal/raft/log"
	"atlasdb/internal/raft/replication"
	"atlasdb/internal/raft/snapshot"
)

type NodeID = string

type Config struct {
	ID                                                 NodeID
	Members                                            [3]NodeID
	Seed                                               int64
	MinElectionTicks, MaxElectionTicks, HeartbeatTicks uint64
}

// Transport queues requests. The caller delivers replies to the matching node handler.
type Transport interface {
	SendVote(NodeID, election.RequestVote) error
	SendAppend(NodeID, replication.AppendEntries) error
	SendSnapshot(NodeID, snapshot.InstallRequest) error
}

// State is the protocol state for one node. Treat returned observations as copies.
type State struct {
	Persistent               raftlog.State
	Role                     election.Role
	CommitIndex, LastApplied uint64
	Progress                 map[NodeID]replication.Progress
}

type Node struct {
	// TODO: add state, dependencies, logical deadlines, and pending client requests.
}

func NewNode(config Config, transport Transport, store raftlog.Store, machine StateMachine) (*Node, error) {
	panic("TODO: initialize one replica and restore its durable boundaries")
}

func (n *Node) State() State {
	panic("TODO: return an observation of this replica for tracing")
}
