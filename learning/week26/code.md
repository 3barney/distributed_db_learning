# Code · Clocks, ordering, and failure models

> **Trace before building.** Which information must the receiver have to update its logical clock when a delayed message arrives?

Implement Lamport logical clocks and a small event simulator that records local events, sends, receives, and causal edges.

- Give each simulated process a logical clock and support local events and message sends and receives.
- Record process IDs, event IDs, message identity, and both clock readings when available. Make the event graph reconstructable from the trace.
- Construct an execution with both a causal chain and two independent events. Provide a way to change their wall-clock timestamps without changing the message edges.

## Starter files

- Implement `Lamport.Tick` and `Lamport.Receive`, then fill in `Simulator.Local`, `Send`, `Deliver`, and `History`. The caller supplies wall-clock timestamps so the same message graph can be replayed under different clock readings. [Clock and event simulator](../../code/internal/clock/clock.go)
- Fill in `TestCausalEdges` and `TestTimeoutObservations` with independently scheduled events, a send/receive chain, and two locally indistinguishable timeouts. [Clock test stubs](../../code/internal/clock/clock_test.go)
