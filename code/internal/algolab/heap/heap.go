// Package heap contains Week 5 heap, merge iterator, and external sort exercises.
package heap

type MinHeap[T any] struct {
	items []T
	less  func(T, T) bool
}

// Iterator returns a value and true, a clean end and false, or an error.
type Iterator[T any] interface {
	Next() (T, bool, error)
}

func New[T any](less func(T, T) bool) *MinHeap[T] {
	panic("TODO: initialize the heap ordering")
}

func (h *MinHeap[T]) Build(values []T) {
	panic("TODO: construct a heap from the input")
}

func (h *MinHeap[T]) Push(value T) {
	panic("TODO: insert into the heap")
}

func (h *MinHeap[T]) Pop() (T, bool) {
	panic("TODO: remove the minimum")
}

func (h *MinHeap[T]) Peek() (T, bool) {
	panic("TODO: inspect the minimum")
}

func HeapSort[T any](values []T, less func(T, T) bool) {
	panic("TODO: sort using the heap")
}

func Merge[T any](sources []Iterator[T], less func(T, T) bool) Iterator[T] {
	panic("TODO: merge the sorted iterators and propagate input errors")
}
