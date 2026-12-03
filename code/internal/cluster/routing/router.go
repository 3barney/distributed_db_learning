package routing

import (
	"context"

	"atlasdb/internal/cluster/placement"
	"atlasdb/internal/network"
	"atlasdb/internal/raft"
)

// Target is a routing hint. The receiver checks its epoch, shard and local role.
type Target struct {
	Epoch  placement.Epoch
	Shard  placement.ShardID
	Leader raft.NodeID
}

type RoutedRequest struct {
	Target  Target
	Request network.Request
}

type Reply struct {
	Response network.Response
	Redirect *Target
}

type Directory interface {
	Locate(ctx context.Context, key []byte) (Target, error)
}

type Transport interface {
	Send(ctx context.Context, request RoutedRequest) (Reply, error)
}

type Router struct {
	Directory Directory
	Transport Transport
}

func (r *Router) Call(ctx context.Context, request network.Request) (network.Response, error) {
	panic("TODO: select the shard and retry a stale hint with the same request identity")
}

// ValidateTarget checks ownership for the key, or every key in a same-shard batch.
// The receiver supplies its local state and partition map independently of the routing hint.
func ValidateTarget(request RoutedRequest, actual Target, mapping Partition) error {
	panic("TODO: check keys, receiving shard, leader, and epoch before allowing a mutation")
}
