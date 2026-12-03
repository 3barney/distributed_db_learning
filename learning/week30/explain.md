# Explain · Leader election

> **Defend from memory.** What would your vote trace show if the shortest election timeout always belonged to a candidate with a stale log?

- Why can randomized timeouts help end repeated split votes? Which conditions must improve before the cluster can make progress?
- Show how a candidate's up-to-date-log check contributes to future leader safety. Why would one vote per term alone be insufficient?

Complete the [written explanation](../docs/algorithms/week30-raft-leader-election.md) using one of your own traces or measurements. Rehearse the argument without notes.
