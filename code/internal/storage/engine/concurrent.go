package engine

import (
	"atlasdb/internal/storage"
	"atlasdb/internal/storage/mvcc"
)

func (db *DB) CompareAndSwap(key []byte, expected storage.ExpectedValue, replacement []byte) (bool, error) {
	panic("TODO: serialize comparison and mutation at a single linearization point")
}

func (db *DB) Snapshot() (mvcc.Snapshot, error) {
	panic("TODO: register a stable snapshot of the current DB")
}
