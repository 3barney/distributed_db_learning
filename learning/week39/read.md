# Read · Partitioning and consistent hashing

> **Predict before the reading.** On a ring numbered 0–15 with tokens 3 and 12, which of hashes 1, 5, 9, and 15 would change owner when token 8 is added under the clockwise successor rule?

## Watch

At the consistent-hashing ring, draw the keys owned by each server. Add one server, predict which existing keys move, and check the prediction against the ring rule. [Lindsey Kuper, UCSC CSE138 Lecture 15 · Introduction to Sharding and Consistent Hashing](https://www.youtube.com/watch?v=uNQGP0yupn0)

## Read and annotate

1. Read §4.2, PDF pp. 3–4. Trace the successor rule across the wraparound point, then list the keys that change owner when a node joins. [Stoica et al., Chord (SIGCOMM 2001)](https://pdos.csail.mit.edu/papers/chord%3Asigcomm01/chord_sigcomm.pdf#page=3)
2. Read §4.2, PDF pp. 5–6. Draw several virtual nodes on one physical server and predict how removing that server redistributes ownership. [DeCandia et al., Dynamo (2007)](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=5)
3. Read printed pp. 201–205. Use the same sample keys for range and hash partitioning. Explain what happens to an ordered scan and to a heavily requested single key. [Kleppmann, Designing Data-Intensive Applications, 1st ed. (2017), ch. 6](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

## Before you code

Bring a hand-calculated ownership table for modulo hashing, consistent hashing, and fixed logical shards. Record the expected fraction of moved keys for your small example before measuring the million-key workload.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
