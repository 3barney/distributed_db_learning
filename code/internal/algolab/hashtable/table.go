// Package hashtable contains the Week 3 open-addressed table.
package hashtable

// Hash is injectable so tests can force keys to collide.
type Hash func(key []byte) uint64

type Table[V any] struct {
	// TODO: define slot states, capacity, occupancy, and probe counts.
}

type Stats struct {
	Capacity, Live, Deleted int
	Probes                  uint64
}

func New[V any](capacity int, maxLoad float64, hash Hash) *Table[V] {
	panic("TODO: initialize the open-addressed table and choose a default hash when hash is nil")
}

func (t *Table[V]) Put(key []byte, value V) {
	panic("TODO: insert or replace and resize as required")
}

func (t *Table[V]) Get(key []byte) (V, bool) {
	panic("TODO: probe for a matching live entry")
}

func (t *Table[V]) Delete(key []byte) bool {
	panic("TODO: remove a matching entry while preserving probe chains")
}

func (t *Table[V]) Stats() Stats {
	panic("TODO: report live entries, tombstones, capacity, and cumulative probes")
}
