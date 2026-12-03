# Read · Cluster metadata and placement

> **Predict before the reading.** A client retains the previous placement. Where would you expect its first request to be checked?

## Watch

Watch Andy Pavlo’s **Introduction to Distributed Databases**, CMU 15-445/645, Fall 2024, lecture 22. Focus on partitioning and placement. On paper, separate the key-to-partition rule from the partition-to-server assignment. [Individual lecture](https://www.youtube.com/watch?v=o7bjRUcDMx0)

## Read

- In *Bigtable* §§5.1–5.2, trace a lookup through the tablet hierarchy and the response to a stale tablet location. Write down which location information the client can cache. [Bigtable, PDF pp. 4–6](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=4)
- In *Dynamo* §4.8, identify how nodes learn membership changes. Compare the source of that knowledge with an operator-supplied AtlasDB configuration. [Dynamo, PDF pp. 8–9](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf#page=8)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 6, **printed pp. 213–215**, “Operations: Automatic or Manual Rebalancing” and the start of “Request Routing”. Identify an operator decision that must be recorded durably for a restart. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch06.html)

## Apply it to AtlasDB

Write one ownership entry for epoch E and its replacement at E+1. Trace a request arriving with E after the change. Identify which fields the server checks before accepting it or returning a redirect.

[Week 42 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
