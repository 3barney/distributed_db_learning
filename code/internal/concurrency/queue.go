// Package concurrency contains the bounded producer-consumer queue exercise.
package concurrency

// Queue blocks while full or empty. Document how buffered items behave on Close.
type Queue[T any] struct {
	// TODO: track the buffer and protect its predicates with a mutex and condition variables.
}

func NewQueue[T any](capacity int) *Queue[T] {
	panic("TODO: initialize the bounded queue")
}

func (q *Queue[T]) Put(value T) error {
	panic("TODO: enqueue an item or report shutdown")
}

func (q *Queue[T]) Take() (T, error) {
	panic("TODO: dequeue an item or report shutdown")
}

func (q *Queue[T]) Close() {
	panic("TODO: signal shutdown to every blocked caller")
}
