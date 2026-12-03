# Read · Sparse indexes and Bloom filters

> **Predict before the reading.** For the same table, which queries do you expect filtering to help most: known-present keys or keys absent between stored keys?

## Watch

Watch the Bloom filter segment. At the bit-array example, predict the result of one present-key probe and one absent-key probe before the lecturer queries the filter. [CMU 15-445, Fall 2025, lecture 9 · Indexes & Filters II](https://www.youtube.com/watch?v=PjST2n7abAY)

## Read

- Bloom, “Space/Time Trade-offs in Hash Coding with Allowable Errors” (1970), printed pp. 422–425. Identify the membership error the scheme permits and the costs the author measures. [Bloom paper](https://crystal.uta.edu/~mcguigan/cse6350/papers/Bloom.pdf)
- Chang et al., *Bigtable* (2006), PDF pp. 3–4 on the block index and p. 7, “Bloom filters.” Mark where an absent key can avoid an SSTable read and what a positive filter result leaves to check. [Bigtable paper](https://www.usenix.org/legacy/event/osdi06/tech/chang/chang.pdf#page=7)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 3, printed pp. 76–79. Use the sparse-index example to choose a representative key for each of three sorted blocks. [O’Reilly, chapter 3](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

## Apply it to AtlasDB

Trace three lookups through your Week 14 layout: equality at a block boundary, a true negative, and a false positive. For each, count the candidate blocks and predict the effect of changing bits per key.

[Week 15 checklist](README.md) · [Reading library](../docs/reading.md)
