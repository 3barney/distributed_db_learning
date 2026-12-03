// Package storage defines AtlasDB's local API and the records shared by storage layers.
package storage

type Mutation struct {
	Key    []byte
	Value  []byte
	Delete bool
}

// Iterator visits visible key/value pairs. Inspect Err after Next returns false.
// Key and Value remain valid until the next call to Next or Close.
type Iterator interface {
	Next() bool
	Key() []byte
	Value() []byte
	Err() error
	Close() error
}

// Engine scans keys in [start, end); a nil endpoint leaves that end unbounded.
type Engine interface {
	Get(key []byte) ([]byte, bool, error)
	Put(key, value []byte) error
	Delete(key []byte) error
	ApplyBatch(ops []Mutation) error
	Scan(start, end []byte) (Iterator, error)
	Close() error
}

// Entry retains tombstones and version information inside the storage layers.
type Entry struct {
	Mutation
	Sequence uint64
}

// EntryIterator retains all stored versions, sorted by key and newest version first.
type EntryIterator interface {
	Next() (Entry, bool, error)
	Close() error
}

type Source interface {
	// Lookup finds the newest stored entry at or before at, including a tombstone.
	Lookup(key []byte, at uint64) (Entry, bool, error)
	Entries(start, end []byte) (EntryIterator, error)
}

// ExpectedValue distinguishes a missing key from a present empty value in a CAS.
type ExpectedValue struct {
	Value  []byte
	Exists bool
}
