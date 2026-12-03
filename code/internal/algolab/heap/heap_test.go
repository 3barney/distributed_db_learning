package heap

import "testing"

func TestHeapAndSort(t *testing.T) {
	t.Skip("TODO: check heap invariants, sorted output, and duplicate preservation against a reference")
}

func TestMerge(t *testing.T) {
	t.Skip("TODO: merge empty and uneven iterators with ties and an input error")
}

func BenchmarkExternalSort(b *testing.B) {
	b.Skip("TODO: sort 100 MB with a smaller memory budget; verify order and multiplicity and report bytes, passes, temporary files, and elapsed time")
}
