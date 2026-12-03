// Package clock contains the logical-clock and causal-history exercise.
package clock

import "time"

type Lamport struct {
	// TODO: store this process's logical time.
}

func (c *Lamport) Tick() uint64 {
	panic("TODO: timestamp a local or send event")
}

func (c *Lamport) Receive(remoteTime uint64) uint64 {
	panic("TODO: timestamp receipt of a remote event")
}

type EventID struct {
	Process string
	Number  uint64
}

type Event struct {
	ID          EventID
	LogicalTime uint64
	WallTime    time.Time
	Kind        string
	MessageID   string
	Parents     []EventID
}

type Simulator struct {
	// TODO: own the process clocks, pending messages, and recorded event graph.
}

func NewSimulator() *Simulator {
	panic("TODO: create an empty event simulator")
}

func (s *Simulator) Local(process string, wall time.Time) Event {
	panic("TODO: record a local event")
}

func (s *Simulator) Send(from, to, messageID string, wall time.Time) Event {
	panic("TODO: send a uniquely identified simulated message")
}

func (s *Simulator) Deliver(messageID string, wall time.Time) (Event, error) {
	panic("TODO: link a receive event to its send and local predecessor")
}

func (s *Simulator) History() []Event {
	panic("TODO: expose recorded events and causal edges")
}
