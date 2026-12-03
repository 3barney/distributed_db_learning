package appendkv

import "testing"

func TestRestartAgainstMap(t *testing.T) {
	t.Skip("TODO: execute 10,000 seeded operations and reopen every 100; compare visible values with the durable reference state")
}

func TestRestartWithDamagedTail(t *testing.T) {
	t.Skip("TODO: corrupt or truncate the tail and check the documented policy after overwrites and deletes")
}

func BenchmarkRecoveryAndDiskGrowth(b *testing.B) {
	b.Skip("TODO: vary log size and overwrite count, then record startup time and disk bytes")
}
