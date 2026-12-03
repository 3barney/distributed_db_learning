package engine

import (
	"io"

	"atlasdb/internal/storage"
)

// BatchRecord carries one durable, replayable group of mutations.
type BatchRecord struct {
	FirstSequence uint64
	Operations    []storage.Mutation
}

func EncodeBatch(w io.Writer, batch BatchRecord) error {
	panic("TODO: encode one complete batch record")
}

func DecodeBatch(r io.Reader) (BatchRecord, error) {
	panic("TODO: validate an entire batch before exposing its operations")
}

func (db *DB) Recover() error {
	panic("TODO: reconcile the manifest, live tables, and replayable WAL records")
}
