# Read · Raft snapshots and log truncation

> **Predict before the reading.** The leader truncates through index 12 while a disconnected follower ends at 7. Which predecessor will be available for their first ordinary append after a successful install?

## Watch

Focus on log compaction and the follower that falls behind the retained log. Mark the first index that the leader can still send using ordinary log replication. [MIT 6.824, Lecture 7 · Fault Tolerance, Raft (2)](https://www.youtube.com/watch?v=4r8Mz3MMivY)

## Read and annotate

1. Read §7, PDF pp. 11–13, especially Figures 12 and 13. Label the last included term and index, the snapshot contents, and the retained suffix in an example with a disconnected follower. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=11)
2. Read §5.1 through §5.1.1, printed pp. 51–53. Describe which applied state is captured and how the snapshot boundary stays associated with that state. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=68)

## Before you code

Sketch a follower before disconnection and after snapshot installation. Mark the next log entry it needs and predict what would go wrong if snapshot bytes and metadata described different prefixes.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
