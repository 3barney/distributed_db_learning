package backup

import (
	"context"
	"io"

	"atlasdb/internal/cluster/placement"
)

type Metadata struct {
	FormatVersion uint32
	Shard         placement.ShardID
	Epoch         placement.Epoch
	LastApplied   uint64
	Term          uint64
	KeyCount      uint64
	Checksum      []byte
}

type Shard interface {
	Capture(ctx context.Context) (Metadata, io.ReadCloser, error)
	Restore(ctx context.Context, metadata Metadata, input io.Reader) error
}

// Save writes a consistent per-shard backup and the metadata identifying the capture.
func Save(ctx context.Context, shard Shard, directory string) (Metadata, error) {
	panic("TODO: record the shard capture and its integrity metadata")
}

func Verify(ctx context.Context, directory string) (Metadata, error) {
	panic("TODO: validate metadata, format, and contents of a backup")
}

func Restore(ctx context.Context, directory string, shard Shard) error {
	panic("TODO: validate the capture and restore the identified shard")
}
