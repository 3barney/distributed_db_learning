# Week 25 study checklist

**TCP, RPC, and network protocols** · Phase IV

**13 hours**

- [ ] **Day 1 · 2h** — Read OSTEP's networking material or the transport chapters of Computer Networking: A Top-Down Approach. Trace a message sent over a byte stream.
- [ ] **Day 2 · 2h** — Review MIT 6.5840's introductory RPC material. Define the frame, request identity, timeout behavior, and maximum message size.
- [ ] **Day 3 · 2h** — Implement server connection handling and a frame reader that handles incomplete and consecutive messages.
- [ ] **Day 4 · 2h** — Build the client library and request timeout path. Specify what the client can infer from a lost response.
- [ ] **Day 5 · 2h** — Test fragmented frames, consecutive requests on one connection, and malformed or oversized frames.
- [ ] **Day 6 · 2h** — Disconnect a client and send duplicate requests. Record server execution and client observations separately.
- [ ] **Day 7 · 1h** — Explain why stream boundaries differ from request boundaries and how a successful write can time out.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Expose the single-node engine through a TCP RPC server and client with framed, size-bounded requests, request IDs, timeouts, and protocol tests.
- [learning/docs/architecture/week25-tcp-rpc.md](../docs/architecture/week25-tcp-rpc.md) — Specify the framing, bounds, request identity, and timeout semantics of the single-node RPC protocol.
- [learning/docs/benchmarks/week25.md](../docs/benchmarks/week25.md) — Record fragmented and consecutive frames, malformed requests, disconnects, and duplicates with client and server observations.

[← Week 24](../week24/README.md) · [Year overview](../README.md) · [Week 26 →](../week26/README.md)
