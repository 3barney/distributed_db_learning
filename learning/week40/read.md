# Read · Client routing

> **Predict before the reading.** The address cached for shard 2 now leads a different group. What result should you predict for a request whose key still maps to shard 2?

## Watch

Watch Harshit Gangal’s **Life of a Query in Vitess** (FOSDEM 2023). Follow a client request through the routing layer to the database that owns its data. Draw that part of the path again using AtlasDB’s router, shard ID, and leader hint. [Individual recording (MP4)](https://video.fosdem.org/2023/K.3.201/life_query_vitess.mp4) · [Talk page with alternate format](https://archive.fosdem.org/2023/schedule/event/life_query_vitess/)

## Read

- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 214–216**, “Request Routing” through the start of “Parallel Query Execution”. Label where each routing option keeps its placement information. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)
- In *Dynamo* §§4.2–4.3 and the opening of §4.5, follow a key from the ring to a preference list and a coordinator. Mark where that coordinator’s role differs from a Raft leader’s. [Dynamo, PDF pp. 5–7](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=5)

## Apply it to AtlasDB

Trace two attempts with the same request ID across a leader change. Show the wrong hint on the first attempt and the server check that keeps the request on the correct shard.

[Week 40 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
