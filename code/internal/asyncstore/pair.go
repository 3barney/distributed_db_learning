// Package asyncstore is the two-replica experiment for Week 27.
package asyncstore

type ReplicaID int

const (
	Left ReplicaID = iota
	Right
)

// Event is one invocation, completion, or replication delivery in logical time.
type Event struct {
	Step       uint64
	RequestID  string
	Replica    ReplicaID
	Kind       string
	Key, Value []byte
	Found      bool
}

type Update struct {
	ID         uint64
	From, To   ReplicaID
	Key, Value []byte
}

type Pair struct {
	// TODO: keep independent state for the two replicas and pending deliveries.
}

func NewPair() *Pair {
	panic("TODO: create the two independent replicas")
}

func (p *Pair) Put(replica ReplicaID, requestID string, key, value []byte) error {
	panic("TODO: distinguish the local write and its asynchronous copy")
}

func (p *Pair) Get(replica ReplicaID, requestID string, key []byte) ([]byte, bool, error) {
	panic("TODO: read the addressed replica and record the client observation")
}

func (p *Pair) SetPartition(active bool) {
	panic("TODO: control delivery across the simulated partition")
}

func (p *Pair) Pending() []Update {
	panic("TODO: expose copies waiting for delivery")
}

func (p *Pair) Deliver(updateID uint64) error {
	panic("TODO: deliver a selected replication update")
}

func (p *Pair) History() []Event {
	panic("TODO: report the ordered client and replication events")
}
