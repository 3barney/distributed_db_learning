# Read · Planned shard migration

> **Predict before the reading.** A client writes during the last minute of copying. Which trace would tell you whether that write belongs in the snapshot?

## Watch

Watch Deepthi Sigireddi’s **Horizontal Scaling with Vitess** (Open Source Summit 2021). Focus on the resharding demonstration. Identify the old placement, new placement, copy, and traffic switch. On your sketch, mark where AtlasDB pauses writes for its maintenance-mode transfer. [Individual recording](https://www.youtube.com/watch?v=6ZZkxrM7Rk0)

## Read

- Read §7 and Figure 13 in the extended *Raft* paper. Identify which index and term describe the state included in a snapshot. [Raft, PDF pp. 11–13](https://raft.github.io/raft.pdf#page=11)
- Compare the key assignment illustration in *Chord* §4.2, the transfer on node changes in *Dynamo* §4.9, and tablet assignment in *Bigtable* §5.2. For each, write down what determines ownership. [Chord, PDF pp. 3–4](https://pdos.csail.mit.edu/papers/chord:sigcomm01/chord_sigcomm.pdf#page=3) · [Dynamo, PDF pp. 9–10](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=9) · [Bigtable, PDF pp. 5–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=5)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 209–214**, “Rebalancing Partitions” through “Operations: Automatic or Manual Rebalancing”. Identify what changes when logical shard IDs stay fixed but physical placement moves. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

## Apply it to AtlasDB

Draw the stop-writes, snapshot, transfer, verify, and epoch-activation sequence. At each step mark the authoritative placement and the result of an attempted write. Repeat the trace with a failed transfer.

[Week 43 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
