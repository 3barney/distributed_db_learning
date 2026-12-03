# AtlasDB · Build a distributed database in Go

[Start Week 1](week01/README.md) · [Reading library](docs/reading.md) · [Milestones and assessment](docs/milestones.md) · [Project layout](docs/layout.md)

Build one key-value database over 52 weeks. A search algorithm becomes a tool for finding data in an ordered file. A skip list becomes the in-memory store. The final demonstration runs four shards with three replicas each across six local processes, then exercises leader failure, recovery, and a planned shard migration.

## How to use a week

For a live study session, say **“Tutor me through Week 1 using the tutor guides in learning/.”** Each week's checklist links to a tutor guide and a skill map in its assignment. The tutor asks one question at a time, checks your work, and records the evidence and next question for your next session. [Socratic teaching method](tutor.md) · [Week 1 tutor](week01/tutor.md) · [Resume a saved session](progress.md)

Open the week's checklist, then follow **Read**, **Code**, **Evaluate**, and **Explain**. Tick a day after completing the work. The **Deliverables** section identifies what to build and what evidence to save. The linked report outlines are yours to fill with proofs, histories, measurements, and design decisions.

Use the **Assignment** link in the weekly index to fill in your worksheet. Record your answers there or link directly to your completed reports, tests, and measurements. For example, when Week 1 is ready, ask in this chat to review `learning/week01/assignment.md` and the linked work.

Open **Starter files** in each week's Code guide to find the editable Go files for that assignment. Use the same packages as you move through the weeks. In Week 1, begin with the [algorithm starters](week01/code.md#starter-files). At the capstone, follow the [release and demonstration starters](week52/code.md#starter-files).

The Go module is in [code/](../code/) and targets Go 1.18 with the standard library. From the project root, run `cd code` before running Go commands. Run `go build ./...` to check compilation and `go test -v ./...` to see which exercises are still skipped. Replace the relevant TODO bodies, turn the test prompts into assertions, and remove each skip when its test is ready. Benchmark and fuzz entry points have the same convention. A successful compile or a skipped test supplies no correctness evidence.

The source estimates 12–15 hours per week. These checklists use the supplied Week 1 schedule throughout. That gives you six two-hour days and a one-hour written and oral review, or **676 planned hours**. The later daily breakdowns and filenames organize the original weekly assignments. Extend a week when its correctness checks need more work. [Original 52-week curriculum, second response](https://chatgpt.com/share/6afd910f-d810-83ea-a9e5-66e1baa3ab4b)

## Weekly index

### Phase I · Algorithms, data structures, and persistence

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 01 | [Go, computational thinking, and correctness](week01/README.md) | [Fill in](week01/assignment.md) |
| 02 | [Arrays, memory layouts, and amortized analysis](week02/README.md) | [Fill in](week02/assignment.md) |
| 03 | [Hash tables from scratch](week03/README.md) | [Fill in](week03/assignment.md) |
| 04 | [Binary search trees and balancing](week04/README.md) | [Fill in](week04/assignment.md) |
| 05 | [Heaps, priority queues, and external sorting](week05/README.md) | [Fill in](week05/assignment.md) |
| 06 | [Skip lists and randomized algorithms](week06/README.md) | [Fill in](week06/assignment.md) |
| 07 | [B-trees and B+ trees](week07/README.md) | [Fill in](week07/assignment.md) |
| 08 | [Disk pages and buffer pools](week08/README.md) | [Fill in](week08/assignment.md) |
| 09 | [Bloom filters, bitsets, and probabilistic analysis](week09/README.md) | [Fill in](week09/assignment.md) |
| 10 | [File I/O and binary serialization](week10/README.md) | [Fill in](week10/assignment.md) |
| 11 | [Write-ahead logging and crash consistency](week11/README.md) | [Fill in](week11/assignment.md) |
| 12 | [Your first persistent database](week12/README.md) | [Fill in](week12/assignment.md) |

### Phase II · The LSM storage engine

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 13 | [LSM-tree theory and memtables](week13/README.md) | [Fill in](week13/assignment.md) |
| 14 | [SSTable construction](week14/README.md) | [Fill in](week14/assignment.md) |
| 15 | [Sparse indexes and Bloom filters](week15/README.md) | [Fill in](week15/assignment.md) |
| 16 | [Multi-table reads and merge iterators](week16/README.md) | [Fill in](week16/assignment.md) |
| 17 | [Flushes and metadata manifests](week17/README.md) | [Fill in](week17/assignment.md) |
| 18 | [Compaction algorithms](week18/README.md) | [Fill in](week18/assignment.md) |
| 19 | [Recovery and atomic batches](week19/README.md) | [Fill in](week19/assignment.md) |
| 20 | [Storage-engine integration and benchmarks](week20/README.md) | [Fill in](week20/assignment.md) |

### Phase III · Concurrency and local transactions

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 21 | [Threads, goroutines, locks, and races](week21/README.md) | [Fill in](week21/assignment.md) |
| 22 | [Linearization points and conditional updates](week22/README.md) | [Fill in](week22/assignment.md) |
| 23 | [MVCC and snapshot reads](week23/README.md) | [Fill in](week23/assignment.md) |
| 24 | [Atomic batches and isolation](week24/README.md) | [Fill in](week24/assignment.md) |

### Phase IV · Networking and distributed systems foundations

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 25 | [TCP, RPC, and network protocols](week25/README.md) | [Fill in](week25/assignment.md) |
| 26 | [Clocks, ordering, and failure models](week26/README.md) | [Fill in](week26/assignment.md) |
| 27 | [Consistency models and CAP](week27/README.md) | [Fill in](week27/assignment.md) |
| 28 | [Deterministic distributed simulation](week28/README.md) | [Fill in](week28/assignment.md) |

### Phase V · Raft consensus and replication

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 29 | [Replicated state machines and Raft theory](week29/README.md) | [Fill in](week29/assignment.md) |
| 30 | [Leader election](week30/README.md) | [Fill in](week30/assignment.md) |
| 31 | [Log replication](week31/README.md) | [Fill in](week31/assignment.md) |
| 32 | [Persistent Raft state](week32/README.md) | [Fill in](week32/assignment.md) |
| 33 | [Commitment and state-machine application](week33/README.md) | [Fill in](week33/assignment.md) |
| 34 | [Linearizable reads](week34/README.md) | [Fill in](week34/assignment.md) |
| 35 | [Retries, request identity, and idempotency](week35/README.md) | [Fill in](week35/assignment.md) |
| 36 | [Raft snapshots and log truncation](week36/README.md) | [Fill in](week36/assignment.md) |
| 37 | [Raft fault-injection campaign](week37/README.md) | [Fill in](week37/assignment.md) |
| 38 | [Integrate Raft with your LSM engine](week38/README.md) | [Fill in](week38/assignment.md) |

### Phase VI · Sharding, routing, and data movement

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 39 | [Partitioning and consistent hashing](week39/README.md) | [Fill in](week39/assignment.md) |
| 40 | [Client routing](week40/README.md) | [Fill in](week40/assignment.md) |
| 41 | [Multiple Raft groups](week41/README.md) | [Fill in](week41/assignment.md) |
| 42 | [Cluster metadata and placement](week42/README.md) | [Fill in](week42/assignment.md) |
| 43 | [Planned shard migration](week43/README.md) | [Fill in](week43/assignment.md) |
| 44 | [Distributed integration testing](week44/README.md) | [Fill in](week44/assignment.md) |

### Phase VII · Performance, reliability, and operations

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 45 | [Observability and distributed debugging](week45/README.md) | [Fill in](week45/assignment.md) |
| 46 | [Performance engineering](week46/README.md) | [Fill in](week46/assignment.md) |
| 47 | [Backup, restore, and data integrity](week47/README.md) | [Fill in](week47/assignment.md) |
| 48 | [Security and operational limits](week48/README.md) | [Fill in](week48/assignment.md) |

### Phase VIII · Final capstone and engineering defense

| Week | Study checklist | Assignment |
| ---: | --- | --- |
| 49 | [Correctness testing](week49/README.md) | [Fill in](week49/assignment.md) |
| 50 | [Stress testing and benchmark report](week50/README.md) | [Fill in](week50/assignment.md) |
| 51 | [Architecture and tradeoff defense](week51/README.md) | [Fill in](week51/assignment.md) |
| 52 | [Final release and demonstration](week52/README.md) | [Fill in](week52/assignment.md) |
