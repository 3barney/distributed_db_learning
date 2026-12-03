// Package histories records client-visible operations and checks the single-key model.
package histories

import (
	"context"
	"time"

	"atlasdb/internal/network"
)

type CallID uint64

type Call struct {
	ID      CallID
	Invoked time.Duration // Relative to one shared observation clock.
	Request network.Request
}

// A missing completion leaves the operation pending. A timeout can leave its effect unknown.
type Completion struct {
	At       time.Duration
	Response network.Response
	Outcome  string
}

type Operation struct {
	Call
	Completed *Completion
}

type Recorder struct {
	// TODO: choose concurrency-safe storage and a common time origin.
}

func (r *Recorder) Invoke(request network.Request) CallID {
	panic("TODO: capture the invocation, client, arguments and time")
}

func (r *Recorder) Complete(id CallID, response network.Response, outcome string) {
	panic("TODO: pair the completion with its recorded invocation")
}

func (r *Recorder) History() []Operation {
	panic("TODO: return a consistent history including unresolved calls")
}

type Value struct {
	Present bool
	Bytes   []byte
}

// Step is the sequential model for one completed single-key operation.
func Step(before Value, request network.Request, observed network.Response) (after Value, legal bool) {
	panic("TODO: check the observed GET, PUT, DELETE, or CAS against the sequential contract")
}

type Verdict struct {
	Status  string // Legal, illegal, or inconclusive under the checker's limits.
	Witness []CallID
}

// Both implementations consume the same input model and report time-limited runs explicitly.
func CheckSmall(ctx context.Context, history []Operation) (Verdict, error) {
	panic("TODO: check small histories against real-time precedence and the sequential model")
}

func CheckLarge(ctx context.Context, history []Operation) (Verdict, error) {
	panic("TODO: adapt the model, events and pending calls to the selected external checker")
}
