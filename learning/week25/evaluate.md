# Evaluate · TCP, RPC, and network protocols

> **Predict before checking.** For the same valid framed request delivered whole and split after each header byte, what difference do you predict in handler invocations?

- Split a valid frame at several offsets and send multiple frames on one connection. Verify each valid request produces its specified result.
- Test malformed and oversized lengths, incomplete payloads, and a connection closed by the client. Check that the server remains usable.
- Send a duplicate request and interrupt a response after execution. Compare client-visible outcomes with server execution and document the retry behavior this version provides.

Use the [Week 25 evidence sheet](../docs/benchmarks/week25.md) to record the cases, observations, and conclusions.
