# Read · Observability and distributed debugging

> **Predict before the reading.** What do you predict the client will notice if only the follower outside the fastest majority slows down?

## Watch

Watch Jeff Dean’s **Achieving Rapid Response Times in Large Online Services** (Velocity 2014). Pause at the fan-out example and predict how the probability of waiting for a slow response changes as the number of participants grows. [Individual keynote](https://www.youtube.com/watch?v=1-3Ahy7Fxsc)

## Read

- Read Dean and Barroso, *The Tail at Scale*, **printed pp. 74–77** (PDF pp. 1–4). Identify two causes of latency variation and find the fan-out example. Mark which parts of its waiting rule apply to an AtlasDB quorum write. [Paper, starting on printed p. 74](https://cseweb.ucsd.edu/classes/sp18/cse124-a/post/schedule/p74-dean.pdf#page=1)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 1, **printed pp. 13–17**, “Describing Performance”. Sketch a distribution with the same median but a worse p99. Label the unit and observation interval. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch01.html)

## Apply it to AtlasDB

Trace a single mutation from client through Raft to storage. Mark where a request ID, a duration, and a replication-lag measurement would help distinguish a slow follower from slow local writes.

[Week 45 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
