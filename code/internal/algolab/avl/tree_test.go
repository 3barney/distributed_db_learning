package avl

import "testing"

func TestTreeMutations(t *testing.T) {
	t.Skip("TODO: exercise leaf, one-child, and two-child deletion plus AVL rotations; validate independently after each mutation")
}

func TestOrderedTreesAgainstModel(t *testing.T) {
	t.Skip("TODO: compare both implementations with ordered reference keys after randomized changes")
}

func BenchmarkSortedInserts(b *testing.B) {
	b.Skip("TODO: insert 10,000 sorted keys into both trees and record height and search comparisons")
}
