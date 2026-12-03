package raft

import "context"

func (n *Node) Read(ctx context.Context, key []byte) (Result, error) {
	panic("TODO: order the read via the replicated log and wait for the corresponding result")
}
