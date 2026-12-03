package benchmarks

import "testing"

func BenchmarkStorageWorkloads(b *testing.B) {
	b.Skip("TODO: Week 20: separate sequential and random writes, present and absent reads, scans and recovery")
}

func BenchmarkParameterSweep(b *testing.B) {
	b.Skip("TODO: Week 46: vary one parameter per comparison and retain at least five runs per workload")
}

func BenchmarkReplicaFailure(b *testing.B) {
	b.Skip("TODO: Week 50: compare a healthy baseline with one replica down, then time recovery with a stated end condition")
}
