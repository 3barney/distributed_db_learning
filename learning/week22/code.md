# Code · Linearization points and conditional updates

> **Trace before building.** Where should the comparison and replacement sit relative to competing mutations in your locking scheme?

Add a serialized or carefully locked mutation path, implement compare-and-swap, and test contended conditional increments.

- Define match and mismatch outcomes, including what callers observe when a key is absent.
- Choose one mutation path from the curriculum. Mark the state checked by CAS, the state it changes, and how other operations can observe each outcome.
- Use a CAS loop in each counter client, distinguishing a comparison failure from a successful increment.

## Starter files

- Implement `DB.CompareAndSwap` and coordinate it with the other mutation methods. `ExpectedValue.Exists` represents the expected presence separately from an empty value. A successful comparison installs the replacement. [CAS stub](../../code/internal/storage/engine/concurrent.go) · [Expected value](../../code/internal/storage/storage.go) · [Other mutation methods](../../code/internal/storage/engine/engine.go)
- Fill in `TestContendedCAS` with conflicting attempts and counter increments, retaining their invocation and completion intervals. [CAS test](../../code/internal/storage/engine/engine_test.go)
