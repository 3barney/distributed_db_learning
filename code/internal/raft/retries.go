package raft

import "context"

type Client struct {
	// TODO: choose the client identity, sequence lifetime, and outstanding-request policy.
}

// Prepare assigns an identity once per logical operation.
func (c *Client) Prepare(command Command) (Command, error) {
	panic("TODO: assign a stable identity to a new request")
}

type Leader interface {
	Propose(context.Context, Command) (Result, error)
}

// Submit resolves the current leader on each attempt under the client's retry policy.
func (c *Client) Submit(ctx context.Context, command Command, resolve func(context.Context) (Leader, error)) (Result, error) {
	panic("TODO: retry the prepared request without changing its identity")
}

type ClientOutcome struct {
	Request RequestID
	Result  Result
}

func (m *MemoryMachine) LookupOutcome(id RequestID) (Result, bool) {
	panic("TODO: consult replicated deduplication state")
}
