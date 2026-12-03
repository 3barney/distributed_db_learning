// Package testkit supplies a local process harness for the cluster milestones.
package testkit

import (
	"context"
	"time"

	"atlasdb/internal/cluster"
	"atlasdb/internal/cluster/placement"
	"atlasdb/internal/network"
	"atlasdb/internal/raft"
)

type LocalCluster struct {
	Config placement.Config
	// TODO: track this test's process handles, client connections and data directories.
}

func StartLocal(ctx context.Context, atlasdBinary, configPath, dataDir string) (*LocalCluster, error) {
	panic("TODO: launch each configured replica process in the isolated test directory")
}

func (c *LocalCluster) Status(ctx context.Context) ([]cluster.GroupStatus, error) {
	panic("TODO: query the leaders, memberships, and committed/applied indices")
}

func (c *LocalCluster) Call(ctx context.Context, req network.Request) (network.Response, error) {
	panic("TODO: send an identified operation through the client router")
}

func (c *LocalCluster) StopNode(ctx context.Context, node raft.NodeID) error {
	panic("TODO: stop one process while preserving its data directory")
}

func (c *LocalCluster) RestartNode(ctx context.Context, node raft.NodeID) error {
	panic("TODO: reopen the node with the original configuration and disk state")
}

func (c *LocalCluster) SetLink(ctx context.Context, from, to raft.NodeID, reachable bool, delay time.Duration) error {
	panic("TODO: isolate, slow or heal a link in the local fixture for the assigned fault runs")
}

func (c *LocalCluster) Migrate(ctx context.Context, shard placement.ShardID, next placement.Config) error {
	panic("TODO: run the maintenance-mode migration via the administrative endpoint")
}

func (c *LocalCluster) Close(ctx context.Context) error {
	panic("TODO: release the processes and connections belonging to this run")
}
