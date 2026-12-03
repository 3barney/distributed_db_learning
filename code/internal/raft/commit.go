package raft

import (
	"context"

	raftlog "atlasdb/internal/raft/log"
	"atlasdb/internal/raft/snapshot"
	"atlasdb/internal/storage"
)

type RequestID struct {
	ClientID string
	Sequence uint64
}

// Command is one client operation within one shard. Add encoding when building the log.
type Command struct {
	Request              RequestID
	Operation            string // GET, PUT, DELETE, CAS, or BATCH.
	Key, Expected, Value []byte
	ExpectPresent        bool
	Batch                []storage.Mutation
}

type Result struct {
	Value          []byte
	Found, Swapped bool
}

// StateMachine belongs to one replica. The snapshot methods are the Week 36 extension.
type StateMachine interface {
	Apply(raftlog.Entry) (Result, error)
	AppliedIndex() (uint64, error)
	Checkpoint() (snapshot.Image, error)
	Restore(snapshot.Image) error
}

type MemoryMachine struct {
	// TODO: add KV state, application progress, and Week 35 retry records.
}

func (m *MemoryMachine) Apply(entry raftlog.Entry) (Result, error) {
	panic("TODO: apply an ordered entry to the temporary state machine")
}

func (m *MemoryMachine) AppliedIndex() (uint64, error) {
	panic("TODO: return the state machine's application boundary")
}

func (n *Node) AdvanceCommit() error {
	panic("TODO: advance the commit boundary when Raft permits it")
}

func (n *Node) ApplyCommitted() error {
	panic("TODO: apply available committed entries in order")
}

func (n *Node) Propose(ctx context.Context, command Command) (Result, error) {
	panic("TODO: associate the command with its committed application and reply")
}
