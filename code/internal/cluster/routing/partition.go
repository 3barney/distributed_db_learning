package routing

import (
	"atlasdb/internal/cluster/placement"
	"atlasdb/internal/raft"
)

// Partition maps a key to a logical shard. Placement assigns replicas to that shard.
type Partition interface {
	ShardFor(key []byte) placement.ShardID
}

func Modulo(shards []placement.ShardID) Partition {
	panic("TODO: implement the modulo-hash comparison")
}

func ConsistentRing(shards []placement.ShardID, virtualNodes int) Partition {
	panic("TODO: build the consistent-hash ring and define wraparound and tie handling")
}

func FixedShards(count uint32) Partition {
	panic("TODO: keep the logical mapping stable as physical nodes change")
}

type Distribution struct {
	Keys         int
	KeysPerShard map[placement.ShardID]int
	KeysPerNode  map[raft.NodeID]int // Count one designated owner per key for this experiment.
	ChangedShard int
	ChangedOwner int
}

// Compare reuses the same workload before and after changing the placement.
func Compare(keys [][]byte, before, after Partition, oldOwners, newOwners map[placement.ShardID]raft.NodeID) (Distribution, error) {
	panic("TODO: measure the Week 39 distribution and both reassignment fractions")
}
