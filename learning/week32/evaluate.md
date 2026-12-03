# Evaluate · Persistent Raft state

> **Predict before checking.** If a follower reboots after a durable append but before its reply reaches the leader, what do you predict when the sender retransmits the identical append?

- Crash just before and after persisting a vote. Restart in the same term and present vote requests from both the original and a competing candidate.
- Crash around term changes and log updates. Compare the recovered term, vote, and log with the replies peers actually received.
- Check that no term yields two granted votes by one node to different candidates and that a successful durable append acknowledgment cannot be forgotten merely by restarting.

Use the [Week 32 evidence sheet](../docs/benchmarks/week32.md) to record the cases, observations, and conclusions.
