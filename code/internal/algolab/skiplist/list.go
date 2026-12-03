// Package skiplist provides the Week 6 ordered structure reused by the memtable.
package skiplist

// List orders byte keys lexicographically.
type List[V any] struct {
	// TODO: define the head, forward links, and seeded height generator.
}

type Stats struct {
	MaxHeight     int
	NodesPerLevel []int
	Comparisons   uint64
}

func New[V any](seed int64) *List[V] {
	panic("TODO: initialize a skip list with reproducible random heights")
}

func (l *List[V]) Put(key []byte, value V) {
	panic("TODO: insert or update an ordered key")
}

func (l *List[V]) Get(key []byte) (V, bool) {
	panic("TODO: look up an exact key")
}

func (l *List[V]) Delete(key []byte) bool {
	panic("TODO: remove a key")
}

func (l *List[V]) LowerBound(key []byte) ([]byte, V, bool) {
	panic("TODO: find the first key greater than or equal to the target")
}

// Range uses [start, end). A nil bound is unbounded.
func (l *List[V]) Range(start, end []byte, visit func([]byte, V) bool) {
	panic("TODO: visit matching keys in order until the visitor returns false")
}

func (l *List[V]) Check() error {
	panic("TODO: check ordering and membership across levels")
}

func (l *List[V]) Stats() Stats {
	panic("TODO: report search comparisons, maximum height, and node counts by level")
}
