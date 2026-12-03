package engine

import "atlasdb/internal/storage"

type Options struct {
	MemtableBytes uint64
	BlockBytes    int
	BitsPerKey    int
	// OnBoundary lets a crash test interrupt a named persistence transition.
	OnBoundary func(point string) error
}

// DB connects the WAL, tables, manifests, and version state as you reach each week.
type DB struct {
	// TODO: add the active memtable, live files, and synchronization fields.
}

func Open(directory string, opts Options) (*DB, error) {
	panic("TODO: open or recover the storage engine")
}

func (db *DB) Get(key []byte) ([]byte, bool, error) {
	panic("TODO: read the current visible value")
}

func (db *DB) Put(key, value []byte) error {
	panic("TODO: write a value with the documented durability contract")
}

func (db *DB) Delete(key []byte) error {
	panic("TODO: write a deletion")
}

func (db *DB) ApplyBatch(ops []storage.Mutation) error {
	panic("TODO: publish and recover all mutations atomically")
}

func (db *DB) Scan(start, end []byte) (storage.Iterator, error) {
	panic("TODO: create a visible ordered range iterator")
}

func (db *DB) Close() error {
	panic("TODO: release the engine resources")
}

var _ storage.Engine = (*DB)(nil)
