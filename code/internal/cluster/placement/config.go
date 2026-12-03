// Package placement describes an operator-supplied cluster configuration.
package placement

import "atlasdb/internal/raft"

type ShardID uint32
type Epoch uint64

type Member struct {
	ID      raft.NodeID `json:"id"`
	Address string      `json:"address"`
}

type Shard struct {
	ID       ShardID       `json:"id"`
	Replicas []raft.NodeID `json:"replicas"`
}

type Config struct {
	Epoch  Epoch    `json:"epoch"`
	Nodes  []Member `json:"nodes"`
	Shards []Shard  `json:"shards"`
}

// Validate checks that IDs and placements form a usable topology.
func (c Config) Validate() error {
	panic("TODO: check node IDs, addresses, shard IDs, and distinct replica membership")
}

func Load(path string) (Config, error) {
	panic("TODO: recover and validate the operator configuration")
}

// Publish advances from expected only if that configuration is still current.
func Publish(path string, expected Epoch, next Config) error {
	panic("TODO: document and implement durable epoch activation")
}
