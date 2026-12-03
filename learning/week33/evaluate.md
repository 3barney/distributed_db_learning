# Evaluate · Commitment and state-machine application

> **Predict before checking.** A term-5 success for index 8 from B arrives, followed by an old rejection. What commit-index trajectory do you predict from that delivery order?

- Delay follower acknowledgments and isolate the leader in a minority. Trace the commit index after each event and check monotonicity.
- Use a leader-replacement scenario with an older-term entry present on multiple replicas. Record when each entry may first be considered committed.
- Heal the partition and compare applied entries in order and the resulting state for replicas that have applied the same prefix.

Use the [Week 33 evidence sheet](../docs/benchmarks/week33.md) to record the cases, observations, and conclusions.
