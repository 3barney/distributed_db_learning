# Explain · Retries, request identity, and idempotency

> **Defend from memory.** What should a client hear when it retries an already successful conditional update after losing the reply?

Use your own traces or measurements to complete [Request identity and retry contract](../docs/architecture/week35-request-identity.md) and support the claims you make.

- Specify how the client assigns IDs, advances sequence numbers, and identifies a retry.
- Trace a lost response through the next leader and explain how the original outcome is recovered. State the lifetime of that promise.

## Defend without notes

1. Which events can a client distinguish after a timeout?
2. Which assumptions on client identity, retry order, and retained state bound an exactly-once effects claim?
