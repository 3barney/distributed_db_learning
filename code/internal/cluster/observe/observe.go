package observe

import (
	"time"

	"atlasdb/internal/cluster/placement"
	"atlasdb/internal/raft"
)

// RequestEvent ties one stage of a request to the shard that handled it.
type RequestEvent struct {
	At        time.Time
	Duration  time.Duration
	Shard     placement.ShardID
	Node      raft.NodeID
	ClientID  string
	RequestID uint64
	Stage     string
	Outcome   string
}

// Sample is one observation interval for one node and shard.
type Sample struct {
	At                    time.Time
	Interval              time.Duration
	Node                  raft.NodeID
	Shard                 placement.ShardID
	Requests              uint64
	LeaderChanges         uint64
	ReplicationLagEntries uint64
	WALBytes              int64
	DiskBytes             int64
	CompactionTime        time.Duration
}

type Recorder interface {
	Request(RequestEvent)
	Observe(Sample)
}

// Logger is an editable destination for the metrics and correlated events.
type Logger struct {
	// TODO: choose how to retain or export observations.
}

func (l *Logger) Request(event RequestEvent) {
	panic("TODO: record the request stage, latency, identity, and outcome")
}

func (l *Logger) Observe(sample Sample) {
	panic("TODO: collect the interval counters, durations, lag, and storage gauges")
}
