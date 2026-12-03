// Package vector compares a growing array with a singly linked list in Week 2.
package vector

type Vector[T any] struct {
	data         []T
	resizeCopies uint64
}

type node[T any] struct {
	value T
	next  *node[T]
}

type List[T any] struct {
	head *node[T]
}

func (v *Vector[T]) Append(value T) {
	panic("TODO: append and grow the backing array when necessary")
}

func (v *Vector[T]) Insert(index int, value T) bool {
	panic("TODO: insert at the chosen index and report whether it was valid")
}

func (v *Vector[T]) Remove(index int) (T, bool) {
	panic("TODO: remove the indexed element and report whether it existed")
}

func (v *Vector[T]) Get(index int) (T, bool) {
	panic("TODO: look up the indexed element")
}

func (v *Vector[T]) Len() int {
	panic("TODO: report logical length")
}

func (v *Vector[T]) Cap() int {
	panic("TODO: report current capacity")
}

func (v *Vector[T]) ResizeCopies() uint64 {
	panic("TODO: report copies of existing elements due to capacity growth")
}

func (v *Vector[T]) Each(visit func(T)) {
	panic("TODO: visit elements in sequence")
}

func (l *List[T]) Append(value T) {
	panic("TODO: append a linked node")
}

func (l *List[T]) Each(visit func(T)) {
	panic("TODO: visit list elements in sequence")
}
