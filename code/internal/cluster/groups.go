// Package cluster hosts the independent shard replicas assigned to one process.
package cluster

import (
	"context"

	"atlasdb/internal/cluster/placement"
	"atlasdb/internal/cluster/routing"
	"atlasdb/internal/raft"
)

type GroupStatus struct {
	Shard       placement.ShardID
	Epoch       placement.Epoch
	Leader      raft.NodeID
	Replicas    []raft.NodeID
	CommitIndex uint64
	LastApplied uint64
}

type Host struct {
	ID     raft.NodeID
	Config placement.Config
	Groups map[placement.ShardID]*raft.Node
}

func Open(id raft.NodeID, dataDir string, config placement.Config) (*Host, error) {
	panic("TODO: reopen this node's replicas with independent storage and Raft state per group")
}

func (h *Host) Handle(ctx context.Context, req routing.RoutedRequest) (routing.Reply, error) {
	panic("TODO: validate ownership and dispatch to the appropriate local Raft group")
}

// HandlePeer receives a peer message tagged with its destination group.
func (h *Host) HandlePeer(ctx context.Context, epoch placement.Epoch, shard placement.ShardID, from raft.NodeID, message []byte) error {
	panic("TODO: route peer messages to the named group without crossing shard boundaries")
}

func (h *Host) Status() ([]GroupStatus, error) {
	panic("TODO: report the progress of each local group independently")
}

func (h *Host) Close(ctx context.Context) error {
	panic("TODO: stop and close the groups hosted by this process")
}
