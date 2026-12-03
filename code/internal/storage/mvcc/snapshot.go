package mvcc

import "atlasdb/internal/storage"

// Snapshot reads one fixed committed view. Close releases the view's retention claim.
type Snapshot interface {
	Sequence() uint64
	Get(key []byte) ([]byte, bool, error)
	Scan(start, end []byte) (storage.Iterator, error)
	Close() error
}

type Registry struct {
	// TODO: record live snapshot handles, including handles at the same sequence.
}

func (r *Registry) Pin(sequence uint64) {
	panic("TODO: retain a snapshot sequence")
}

func (r *Registry) Release(sequence uint64) {
	panic("TODO: release one snapshot handle")
}

func (r *Registry) Oldest() (uint64, bool) {
	panic("TODO: report the oldest active snapshot, if any")
}
