// Package log describes consensus state retained across process restarts.
package log

import "atlasdb/internal/raft/snapshot"

type Entry struct {
	Index, Term uint64
	Command     []byte
}

type State struct {
	CurrentTerm uint64
	VotedFor    string // Empty when no vote has been recorded.
	Entries     []Entry
	Snapshot    snapshot.Image
}

// Store recovers an internally consistent vote, log, and snapshot boundary.
type Store interface {
	Load() (State, error)
	Save(State) error
}

// MemoryStore is the simulator's log before introducing disk I/O in Week 32.
type MemoryStore struct {
	// TODO: model saved state independently of the running replica's volatile fields.
}

func (s *MemoryStore) Load() (State, error) {
	panic("TODO: return the saved state for a simulated process")
}

func (s *MemoryStore) Save(state State) error {
	panic("TODO: preserve a copy beyond the simulated process lifetime")
}

type FileStore struct {
	// TODO: choose an on-disk representation and crash-safe publication sequence.
}

func Open(dir string) (*FileStore, error) {
	panic("TODO: open persistent Raft state")
}

func (s *FileStore) Load() (State, error) {
	panic("TODO: restore the latest complete Raft state")
}

func (s *FileStore) Save(state State) error {
	panic("TODO: durably publish the updated term, vote, log, and snapshot")
}
