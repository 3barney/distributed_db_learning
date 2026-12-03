# Week 50 assignment · Stress testing and benchmark report

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Review the Week 45 metrics and Week 46 benchmark runner. Write down which durability promise applies to each configuration you will measure.
- **Day 2 · 2h** — Define the experiment matrix across concurrency, key distribution, payload size, and durability mode. Choose a baseline you can reproduce.
- **Day 3 · 2h** — Extend the benchmark suite to select these parameters and record both configuration and raw output for every run.
- **Day 4 · 2h** — Run the baseline and vary one workload dimension at a time. Capture throughput and p50, p95, and p99 latency.
- **Day 5 · 2h** — Repeat the selected workload with one replica down, restore the replica, and measure recovery time with a stated end condition.
- **Day 6 · 2h** — Collect memory, disk use, and write amplification. Compare timings with disk, CPU, lock, and consensus observations.
- **Day 7 · 1h** — Finish the benchmark report and defend the dominant cost of one read and one write workload from measurements.

</details>

## Reading and preparation

### Watch

- [ ] Watch Florent Poinsard’s **Continuous and Automated Performance Benchmarking for Your Database**. Identify which inputs and environmental settings must be captured to make a comparison repeatable. Apply the idea to the healthy and failed-replica runs of AtlasDB. [Individual talk](https://www.youtube.com/watch?v=Nl2d1cnNNQo)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 1, **printed pp. 11–17**, “Describing Load” and “Describing Performance”. Map each of concurrency, payload size, key distribution, throughput, and latency percentile to either a workload parameter or an observed outcome. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch01.html)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Reopen the measurements and configuration recorded in Weeks 20, 45, and 46. Select one workload you can repeat on the final topology and check how the runner calculated percentiles. [Storage baseline](../docs/benchmarks/week20.md) · [Metrics](../docs/benchmarks/week45.md) · [Performance runs](../docs/benchmarks/week46.md)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] Prepare a blank comparison table for healthy and one-replica-down runs. Include throughput, p50/p95/p99, memory, disk use, write amplification, and recovery time. Define the write-amplification numerator and denominator and the event that ends the recovery timer.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Turn the Week 46 runner into a repeatable stress suite under `code/benchmarks/` and `code/cmd/atlasbench/`. Provide parameters for concurrency, key distribution, payload size, and durability mode. Record a run identifier, configuration, cluster topology, elapsed measurement interval, and location of raw results.

- [ ] Define the healthy baseline and the one-replica-failure run in the same suite. Include a way to record when the failure is introduced and when recovery reaches your defined condition. Document what an acknowledgement means in each durability mode.

### Starter files and interfaces

- [ ] [Stress settings and measurements](../../code/benchmarks/workload.go) — Extend `Run` and `RunWithFailure` with workload dimensions, durability settings, latency percentiles, throughput inputs, storage/heap sizes, write amplification, and recovery time.
- [ ] [Repeatable experiment entry points](../../code/benchmarks/workload_test.go) — Use `BenchmarkReplicaFailure` with the same seed, topology, and workload as the baseline. Wire [atlasbench](../../code/cmd/atlasbench/main.go) and complete the [run script](../../code/benchmarks/run.sh).
- [ ] [Performance report](../docs/benchmarks/week50.md) — Fill in the report from the measured outputs and record the recovery end condition.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 50 evaluation record](../docs/benchmarks/week50.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Establish a repeatable baseline. Record the request mix, input generation, run length, machine, cluster configuration, and repetitions.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Compare controlled changes to concurrency, key distribution, payload size, and durability. Keep each comparison interpretable and retain raw results.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Report throughput and p50/p95/p99 latency alongside memory, disk use, and physical bytes written per logical byte. State units and measurement boundaries.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Repeat a comparable workload with one replica failed. Measure recovery time and show how availability, throughput, and tail latency changed. Connect a bottleneck claim to a profile, a counter, or a timing breakdown.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Select two operations with different limiting costs. Use figures from your report to decide whether disk I/O, consensus round trips, CPU, or lock contention accounts for each result. Show one comparison that could have changed your conclusion.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Explain how changing the workload or durability mode changes the interpretation of the figures. State what was measured directly and what remains an inference.

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] **Build and verify.** A repeatable benchmark suite with configurable concurrency, key distributions, payload sizes, and durability modes, plus the configuration and raw output behind each comparison.

- [ ] [Week 50 stress and benchmark report](../docs/benchmarks/week50.md) — Document how to reproduce every run, present throughput, p50/p95/p99, memory, disk, write amplification, and recovery time, and compare healthy and one-replica-failure results.

## Tutor record

[Week 50 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Control the stress matrix | Unassessed | | |
| Measure tail latency and resources | Unassessed | | |
| Define recovery time | Unassessed | | |
| Defend bottlenecks with evidence | Unassessed | | |

### Evidence log

Add a row for each diagnostic, practice attempt, independent check, or later recall. Mark any help used. Record the prediction before the run and the observed result afterward. For oral checks, quote or summarize the reasoning the learner actually gave.

| ID and date | Skill and check type | Prompt or prediction | Observed answer, output, or link | Help used | Verdict or level change |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

### Session handoff

| Field | Saved state |
| --- | --- |
| Session date, stage, and chosen target | |
| Current focus and material covered | |
| Latest answer and associated evidence ID | |
| Exact pending question and answer status | |
| Observed misconception or missing evidence | |
| Next action or later recall | |

### Assessment outcome

**Integrative problem and verdict** — _Link to the evidence log and record the result._

**Deliverables and critical checks** — _Point to the submitted artifacts and any outstanding check._

**Skills to revisit** — _Name the weakest area supported by the evidence and when to check it again._

## Submit for review

**Open items or feedback requested** — _Name a question or unfinished item, if any._

When ready, ask me to review your submission by sending “Review `learning/week50/assignment.md` and the linked work.”
