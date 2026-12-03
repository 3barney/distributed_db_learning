package simulator

import (
	"atlasdb/internal/raft"
	"atlasdb/internal/raft/election"
	"atlasdb/internal/raft/replication"
	"atlasdb/internal/raft/snapshot"
)

// RaftPeer adapts one group's node to the deterministic process scheduler.
type RaftPeer struct {
	Node   *raft.Node
	Reopen func() (*raft.Node, error)
}

func (p *RaftPeer) Receive(message Message) ([]Message, error) {
	panic("TODO: dispatch the delivered Raft request or reply and return any reply messages")
}

func (p *RaftPeer) Tick(now uint64) error {
	panic("TODO: deliver the scheduler's logical time to the node")
}

func (p *RaftPeer) Restart() error {
	panic("TODO: recreate the replica from saved state using Reopen")
}

// RaftTransport addresses simulated requests from one replica within a group.
type RaftTransport struct {
	From    raft.NodeID
	Network *Network
}

func (t *RaftTransport) SendVote(to raft.NodeID, request election.RequestVote) error {
	panic("TODO: enqueue a vote request")
}

func (t *RaftTransport) SendAppend(to raft.NodeID, request replication.AppendEntries) error {
	panic("TODO: enqueue a heartbeat or log append")
}

func (t *RaftTransport) SendSnapshot(to raft.NodeID, request snapshot.InstallRequest) error {
	panic("TODO: enqueue a snapshot transfer")
}

var _ Process = (*RaftPeer)(nil)
var _ TickingProcess = (*RaftPeer)(nil)
var _ raft.Transport = (*RaftTransport)(nil)
