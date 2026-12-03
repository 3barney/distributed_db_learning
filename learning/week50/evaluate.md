# Evaluate · Stress testing and benchmark report

> **Predict before checking.** Which recorded metric do you predict will recover last after the stopped replica returns?

1. Establish a repeatable baseline. Record the request mix, input generation, run length, machine, cluster configuration, and repetitions.
2. Compare controlled changes to concurrency, key distribution, payload size, and durability. Keep each comparison interpretable and retain raw results.
3. Report throughput and p50/p95/p99 latency alongside memory, disk use, and physical bytes written per logical byte. State units and measurement boundaries.
4. Repeat a comparable workload with one replica failed. Measure recovery time and show how availability, throughput, and tail latency changed. Connect a bottleneck claim to a profile, a counter, or a timing breakdown.

[Week 50 checklist and deliverables](README.md)
