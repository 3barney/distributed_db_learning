// Package simulator is a seeded laboratory for message delivery and process crashes.
package simulator

type Message struct {
	ID       uint64
	From, To string
	Payload  []byte
}

type Process interface {
	Receive(Message) (outgoing []Message, err error)
	Restart() error
}

// A process with logical timers can also receive ticks from the scheduler.
type TickingProcess interface {
	Tick(now uint64) error
}

type Rules struct {
	MinDelay, MaxDelay                    uint64 // Simulated ticks.
	LossProbability, DuplicateProbability float64
}

// Event records a manual or seeded choice. Step orders simultaneous events.
type Event struct {
	Step, Tick uint64
	Kind       string
	Message    Message
	Peer       string
}

type Run struct {
	Seed         int64
	Rules        Rules
	InitialState []byte
	Events       []Event
}

type Network struct {
	// TODO: store processes, logical time, messages, link state, and random source.
}

func New(seed int64, rules Rules) *Network {
	panic("TODO: initialize a deterministic network")
}

func (n *Network) Register(id string, p Process) {
	panic("TODO: register a restartable model")
}

func (n *Network) Send(message Message) error {
	panic("TODO: enqueue a message under the active rules")
}

func (n *Network) Pending() []Message {
	panic("TODO: expose queued messages for manual scheduling")
}

func (n *Network) Deliver(id uint64) error {
	panic("TODO: deliver the selected message")
}

func (n *Network) Delay(id, ticks uint64) error {
	panic("TODO: change the scheduled delivery tick")
}

func (n *Network) Drop(id uint64) error {
	panic("TODO: discard the selected message and record the event")
}

func (n *Network) Duplicate(id uint64) error {
	panic("TODO: schedule another copy with its own delivery identity")
}

func (n *Network) SetLink(from, to string, connected bool) {
	panic("TODO: set a directed link for disconnect, partition, and healing scenarios")
}

func (n *Network) Restart(id string) error {
	panic("TODO: restart a process and apply the documented queue policy")
}

func (n *Network) Step() error {
	panic("TODO: advance simulated time and make a seeded scheduling choice")
}

func (n *Network) Record() Run {
	panic("TODO: return a reproducible run including its initial conditions")
}

// Replay starts with the registered processes in the recorded initial state.
func (n *Network) Replay(run Run) error {
	panic("TODO: replay choices against fresh process models")
}
