package engine

import "atlasdb/internal/storage"

// LookupVisible resolves one user key across the mutable and immutable sources.
func LookupVisible(sources []storage.Source, key []byte, at uint64) ([]byte, bool, error) {
	panic("TODO: resolve versions and tombstones at the supplied sequence")
}

// MergeVisible opens a user-facing scan. Use the Week 5 merge heap on internal iterators.
func MergeVisible(sources []storage.Source, start, end []byte, at uint64) (storage.Iterator, error) {
	panic("TODO: merge overlapping sources into one visible key stream")
}
