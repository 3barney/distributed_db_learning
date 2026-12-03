# Explain · Commitment and state-machine application

> **Defend from memory.** Why does seeing an older-term entry on two replicas require care when deciding which prefix the leader may mark committed?

- Why can a leader not count replicas and directly commit any older-term entry? Explain the distinction between direct and indirect commitment.
- Why must a state machine apply commands in log order? Use two operations on the same key to demonstrate the consequence of swapping them.

Complete the [written explanation](../docs/algorithms/week33-raft-commit-and-apply.md) using one of your own traces or measurements. Rehearse the argument without notes.
