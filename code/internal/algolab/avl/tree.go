// Package avl compares an ordinary binary search tree with an AVL tree in Week 4.
package avl

type OrderedTree interface {
	Put(key, value []byte)
	Get(key []byte) ([]byte, bool)
	Delete(key []byte) bool
	Ascend(visit func(key, value []byte) bool)
	Height() int
	Check() error
}

type BST struct {
	// TODO: define the root and node representation.
}

type AVL struct {
	// TODO: define nodes and their height metadata.
}

var _ OrderedTree = (*BST)(nil)
var _ OrderedTree = (*AVL)(nil)

func (t *BST) Put(key, value []byte) {
	panic("TODO: insert a key or update its value")
}

func (t *BST) Get(key []byte) ([]byte, bool) {
	panic("TODO: search by key")
}

func (t *BST) Delete(key []byte) bool {
	panic("TODO: remove a key and restore invariants")
}

func (t *BST) Ascend(visit func(key, value []byte) bool) {
	panic("TODO: visit keys in order until completion or the visitor returns false")
}

func (t *BST) Height() int {
	panic("TODO: measure tree height using the documented convention")
}

func (t *BST) Check() error {
	panic("TODO: check ordering and all structural invariants independently")
}

func (t *AVL) Put(key, value []byte) {
	panic("TODO: insert a key or update its value")
}

func (t *AVL) Get(key []byte) ([]byte, bool) {
	panic("TODO: search by key")
}

func (t *AVL) Delete(key []byte) bool {
	panic("TODO: remove a key and restore invariants")
}

func (t *AVL) Ascend(visit func(key, value []byte) bool) {
	panic("TODO: visit keys in order until completion or the visitor returns false")
}

func (t *AVL) Height() int {
	panic("TODO: measure tree height using the documented convention")
}

func (t *AVL) Check() error {
	panic("TODO: check ordering and all structural invariants independently")
}
