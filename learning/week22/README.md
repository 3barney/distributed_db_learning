# Week 22 study checklist

**Linearization points and conditional updates** · Phase III

**13 hours**

- [ ] **Day 1 · 2h** — Read Herlihy and Wing. Draw invocation and response intervals for two overlapping operations.
- [ ] **Day 2 · 2h** — Define successful and failed CAS semantics and identify candidate linearization points in your mutation path.
- [ ] **Day 3 · 2h** — Build a single-writer request queue or a carefully locked mutation path that orders competing mutations.
- [ ] **Day 4 · 2h** — Add CAS and document the instant at which each outcome takes effect. Trace two clients using the same expected value.
- [ ] **Day 5 · 2h** — Run many goroutines incrementing one counter using CAS retry loops. Record successful updates and the final value.
- [ ] **Day 6 · 2h** — Repeat under contention and compare the final counter with the initial value plus successful increments. Analyze one conflicting attempt.
- [ ] **Day 7 · 1h** — Explain the linearization point and why locks alone do not establish the advertised semantics.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Add a serialized or carefully locked mutation path, implement compare-and-swap, and test contended conditional increments.
- [learning/docs/architecture/week22-cas-linearization.md](../docs/architecture/week22-cas-linearization.md) — Specify CAS and its linearization points, using a contended history to justify the chosen mutation path.
- [learning/docs/benchmarks/week22.md](../docs/benchmarks/week22.md) — Record the contended counter test and show that the successful increment count agrees with the final counter.

[← Week 21](../week21/README.md) · [Year overview](../README.md) · [Week 23 →](../week23/README.md)
