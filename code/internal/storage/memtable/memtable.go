package memtable

import "atlasdb/internal/storage"

// Table holds the mutable sorted entries. Add the Week 6 skip list as backing storage.
type Table struct {
	// TODO: choose the skip-list value representation for overwrites and deletions.
}

func New(seed int64) *Table {
	panic("TODO: construct an ordered memtable")
}

func (t *Table) Apply(entry storage.Entry) {
	panic("TODO: record an update or tombstone")
}

func (t *Table) Lookup(key []byte, at uint64) (storage.Entry, bool, error) {
	panic("TODO: find the newest visible internal entry")
}

func (t *Table) Entries(start, end []byte) (storage.EntryIterator, error) {
	panic("TODO: iterate stored entries in internal order")
}

func (t *Table) SizeBytes() uint64 {
	panic("TODO: account for memtable size for the flush threshold")
}

var _ storage.Source = (*Table)(nil)
