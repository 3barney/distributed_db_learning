package sstable

import "testing"

func TestTableFormat(t *testing.T) {
	t.Skip("TODO: Use 100,000 keys and a small annotated fixture; check sortedness, exact reads, and both sides of block boundaries.")
}

func TestCorruptBlock(t *testing.T) {
	t.Skip("TODO: Damage a data block and verify that checksum failure reaches the reader.")
}

func BenchmarkIndexedLookup(b *testing.B) {
	b.Skip("TODO: Compare present and absent lookups with and without a filter at several bits-per-key settings.")
}

func TestIndexBoundaries(t *testing.T) {
	t.Skip("TODO: Check candidate selection and exact key comparisons at boundaries, including absent keys.")
}
