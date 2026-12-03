// Package benchmarks defines the learner's storage and cluster measurements.
package benchmarks

import (
	"context"
	"time"

	"atlasdb/internal/network"
	"atlasdb/internal/storage"
)

type Settings struct {
	RunID, Workload, KeyDistribution, DurabilityMode string
	Seed                                             int64
	Concurrency, PayloadBytes, KeyCount, WriteBatch  int
	MemtableBytes, BlockBytes, Repetitions           int
	Duration                                         time.Duration
	CPUProfilePath, HeapProfilePath                  string
}

type Result struct {
	Settings                                      Settings
	Requests, Errors, LogicalBytes, PhysicalBytes uint64
	Elapsed, P50, P95, P99                        time.Duration
	MemoryBytes, DiskBytes                        int64
	RecoveryTime                                  time.Duration
	RawOutputPath                                 string
}

// Target adapts the benchmark workload to the operations available at that layer.
type Target interface {
	Call(ctx context.Context, req network.Request) (network.Response, error)
	Scan(ctx context.Context, start, end []byte) (storage.Iterator, error)
}

// StorageSuite exercises single-engine reads, writes, scans, and restart.
func StorageSuite(ctx context.Context, open func() (storage.Engine, error), config Settings) ([]Result, error) {
	panic("TODO: run the Week 20 workloads and measure recovery with a fresh reopen")
}

func Run(ctx context.Context, target Target, config Settings) ([]Result, error) {
	panic("TODO: repeat comparable workloads, capture profiles, and retain each sample")
}

type ReplicaFailure interface {
	Stop(ctx context.Context) error
	Restart(ctx context.Context) error
	WaitForRecovery(ctx context.Context) error
}

func RunWithFailure(ctx context.Context, target Target, config Settings, fault ReplicaFailure) ([]Result, error) {
	panic("TODO: repeat the workload with one replica unavailable and measure recovery")
}
