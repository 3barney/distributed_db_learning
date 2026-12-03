# Read · Stress testing and benchmark report

> **Predict before the reading.** How do you expect key skew to affect different shards under the same offered concurrency?

## Watch

Watch Florent Poinsard’s **Continuous and Automated Performance Benchmarking for Your Database**. Identify which inputs and environmental settings must be captured to make a comparison repeatable. Apply the idea to the healthy and failed-replica runs of AtlasDB. [Individual talk](https://www.youtube.com/watch?v=Nl2d1cnNNQo)

## Read

- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 1, **printed pp. 11–17**, “Describing Load” and “Describing Performance”. Map each of concurrency, payload size, key distribution, throughput, and latency percentile to either a workload parameter or an observed outcome. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch01.html)
- Reopen the measurements and configuration recorded in Weeks 20, 45, and 46. Select one workload you can repeat on the final topology and check how the runner calculated percentiles. [Storage baseline](../docs/benchmarks/week20.md) · [Metrics](../docs/benchmarks/week45.md) · [Performance runs](../docs/benchmarks/week46.md)

## Apply it to AtlasDB

Prepare a blank comparison table for healthy and one-replica-down runs. Include throughput, p50/p95/p99, memory, disk use, write amplification, and recovery time. Define the write-amplification numerator and denominator and the event that ends the recovery timer.

[Week 50 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
