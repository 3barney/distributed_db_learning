package bptree

import "testing"

func TestCleanPageReload(t *testing.T) {
	t.Skip("TODO: force eviction in a small pool, reload a clean page, and verify its bytes and point lookups")
}

func TestPagedSplits(t *testing.T) {
	t.Skip("TODO: split a tree across file-backed pages, verify sorted leaf scans, and check pin and dirty-page behavior")
}

func BenchmarkPageCache(b *testing.B) {
	b.Skip("TODO: compare hit rates under random and sequential lookups at a fixed cache capacity")
}
