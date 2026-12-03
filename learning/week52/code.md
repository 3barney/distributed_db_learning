# Code · Final release and demonstration

> **Trace before building.** Which recorded identifiers will connect a failed leader, a recovered write, and the specific release candidate?

## Starter files

- [Release demonstration script](../../code/scripts/demo.sh) — Fill in deployment, leader discovery, failure, restart, migration, acknowledged-data checks, and teardown for the [local topology](../../code/configs/local.example.json).
- [Final release test](../../code/testkit/cluster_test.go) — Build `TestFinalRelease` around the [process fixture](../../code/testkit/cluster.go). Run it against the binaries you will distribute.
- [Benchmark and report packaging](../../code/benchmarks/run.sh) — Package the completed script, [technical report](../docs/architecture/week52-technical-report.md), and [release evidence](../docs/benchmarks/week52.md) alongside the deployment instructions.

## Build assignment

Assemble the v1.0 candidate from the database you developed over the year. Package deployment instructions, automated tests, benchmark scripts, a reproducible six-process local cluster, and the final technical report.

Make the demo runnable from those instructions. Include the four-shard placement with three replicas per shard, leader discovery, the operations used to write across shards, failure and restart, and maintenance-mode shard migration. Preserve the identities and expected effects of acknowledged mutations for later verification.

[Week 52 checklist and deliverables](README.md)
