package raft

import (
	raftlog "atlasdb/internal/raft/log"
	"atlasdb/internal/raft/snapshot"
	"atlasdb/internal/storage"
)

// AppliedBatch is one local atomic update. Its metadata shares the engine WAL
// durability boundary with the user mutations. A read barrier may have no mutation.
type AppliedBatch struct {
	Index, Term uint64
	Mutations   []storage.Mutation
	Outcome     *ClientOutcome
}

type LSMMachine struct {
	// TODO: add the local engine and reserve an unambiguous namespace for metadata.
}

func NewLSMMachine(engine storage.Engine) *LSMMachine {
	panic("TODO: bind the replicated state machine to a local engine")
}

func (m *LSMMachine) Apply(entry raftlog.Entry) (Result, error) {
	panic("TODO: derive and apply the local batch for this committed command")
}

func (m *LSMMachine) Persist(batch AppliedBatch) error {
	panic("TODO: persist mutations, application position, and outcome atomically")
}

func (m *LSMMachine) AppliedIndex() (uint64, error) {
	panic("TODO: recover the application boundary from durable engine state")
}

func (m *LSMMachine) Checkpoint() (snapshot.Image, error) {
	panic("TODO: capture a consistent LSM and retry-state image")
}

func (m *LSMMachine) Restore(image snapshot.Image) error {
	panic("TODO: install a complete engine image and its application boundary")
}

// RecoverApplication runs after Raft has reestablished the committed prefix.
func (n *Node) RecoverApplication() error {
	panic("TODO: reconcile durable local application with the recovered committed prefix")
}

var _ StateMachine = (*MemoryMachine)(nil)
var _ StateMachine = (*LSMMachine)(nil)
