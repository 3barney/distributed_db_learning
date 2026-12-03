// Package bptree is the educational Week 7–8 B+ tree and pager.
package bptree

// Tree starts with in-memory logical pages in Week 7.
type Tree struct {
	// TODO: define internal and leaf pages, separators, and sibling links.
}

func New(logicalPageBytes int) *Tree {
	panic("TODO: initialize an empty tree with a fixed logical page size")
}

func (t *Tree) Get(key []byte) (value []byte, found bool, err error) {
	panic("TODO: route a lookup to its leaf")
}

func (t *Tree) Put(key, value []byte) error {
	panic("TODO: insert and handle leaf, internal, and root splits")
}

// Scan visits [start, end) in order; nil bounds are unbounded.
func (t *Tree) Scan(start, end []byte, visit func(key, value []byte) bool) error {
	panic("TODO: traverse matching keys across leaf pages")
}

func (t *Tree) Height() (int, error) {
	panic("TODO: compute tree height")
}

func (t *Tree) Check() error {
	panic("TODO: validate order, separators, occupancy, linked leaves, and uniform leaf depth")
}
