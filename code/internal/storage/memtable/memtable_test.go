package memtable

import "testing"

func TestMemtableOrdering(t *testing.T) {
	t.Skip("TODO: Check ordered entries, overwrites, absent keys, and retained tombstones against a reference.")
}

func BenchmarkMemtableAndTrees(b *testing.B) {
	b.Skip("TODO: Compare writes to skip-list, AVL, and B+ tree implementations with the same keys.")
}
