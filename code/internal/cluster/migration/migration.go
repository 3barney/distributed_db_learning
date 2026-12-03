package migration

import (
	"context"
	"io"

	"atlasdb/internal/cluster/placement"
)

// Capture identifies the exact state copied from one shard.
type Capture struct {
	Shard       placement.ShardID
	Epoch       placement.Epoch
	LastApplied uint64
	Term        uint64
	KeyCount    uint64
	Checksum    []byte
}

type Source interface {
	PauseWrites(ctx context.Context, shard placement.ShardID, epoch placement.Epoch) error
	Snapshot(ctx context.Context, shard placement.ShardID) (Capture, io.ReadCloser, error)
	ResumeWrites(ctx context.Context, shard placement.ShardID, epoch placement.Epoch) error
}

type Destination interface {
	Stage(ctx context.Context, metadata Capture, data io.Reader) error
	Inspect(ctx context.Context, shard placement.ShardID) (Capture, error)
}

type Cutover interface {
	Activate(ctx context.Context, expected placement.Epoch, next placement.Config) error
}

// Move runs the single-shard, maintenance-mode exercise in Week 43.
func Move(ctx context.Context, shard placement.ShardID, current, next placement.Config, src Source, dst Destination, cutover Cutover) error {
	panic("TODO: coordinate pause, transfer, verification, and durable ownership change")
}
