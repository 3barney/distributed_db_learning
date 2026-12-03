package hashtable

import "testing"

func TestCollisionsAndResizes(t *testing.T) {
	t.Skip("TODO: force collisions through Hash, then delete, reinsert, and grow across tombstones")
}

func TestTableAgainstMap(t *testing.T) {
	t.Skip("TODO: compare 10,000 seeded operation sequences against a map and save any failing seed")
}

func BenchmarkProbes(b *testing.B) {
	b.Skip("TODO: record hit and miss probes at load factors 0.5, 0.7, and 0.9")
}
