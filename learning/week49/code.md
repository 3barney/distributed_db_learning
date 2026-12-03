# Code · Correctness testing

> **Trace before building.** How will your recorder preserve an invocation whose response never arrives?

## Starter files

- [History recorder and sequential model](../../code/testkit/histories/history.go) — Implement `Invoke`, `Complete`, `History`, and `Step`. Specify timeout semantics and preserve calls without completions.
- [History-checker boundaries](../../code/testkit/histories/history.go) — Use `CheckSmall` for a hand-checkable history and `CheckLarge` for the chosen established checker. Supply its adapter when you reach this week.
- [Control and fault scenarios](../../code/testkit/histories/history_test.go) — Complete the legal, stale, and ambiguous controls, then collect histories from [TestFaultedHistories](../../code/testkit/cluster_test.go).

## Build assignment

Use `code/testkit/histories/` for the recorder that drives the local cluster. Give every invocation an operation ID and a client ID. Capture invocation and completion times, input, outcome, returned value, and any timeout. State how times from different clients become comparable.

Define a sequential model for the single-key operations you check, including failed conditional updates. Connect the recorder to a small-history checker and an established checker such as Porcupine for larger runs. Preserve unresolved calls so that an ambiguous timeout cannot silently become an assumed failure. [Porcupine](https://github.com/anishathalye/porcupine)

[Week 49 checklist and deliverables](README.md)
