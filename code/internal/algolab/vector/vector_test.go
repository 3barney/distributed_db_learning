package vector

import "testing"

func TestVectorAgainstSlice(t *testing.T) {
	t.Skip("TODO: compare seeded append, insert, remove, and get operations with a slice including both endpoints and growth boundaries")
}

func TestResizeCopies(t *testing.T) {
	t.Skip("TODO: record copies after 1, 10, 100, 1,000, and 100,000 appends")
}

func BenchmarkTraversal(b *testing.B) {
	b.Skip("TODO: visit equivalent vector and list contents and keep setup out of the timed traversal")
}
