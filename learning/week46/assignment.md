# Week 46 assignment · Performance engineering

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Revisit the LSM-tree and Bigtable papers and predict which operations dominate each workload.
- **Day 2 · 2h** — Define read-heavy, write-heavy, mixed, and scan-heavy workloads and record baseline settings.
- **Day 3 · 2h** — Build a repeatable runner with CPU and memory profiling.
- **Day 4 · 2h** — Make write batching, memtable size, and block size configurable. Plan one change per comparison.
- **Day 5 · 2h** — Run each experiment at least five times, retaining the individual measurements and profiles.
- **Day 6 · 2h** — Compare parameter effects and inspect profiles for the dominant bottleneck.
- **Day 7 · 1h** — Write a tuning decision that distinguishes an algorithmic cost from an implementation inefficiency.

</details>

## Reading and preparation

### Watch

- [ ] Watch the **USE method** and **workload characterization** portions of Brendan Gregg’s **Performance Analysis Methodology** (USENIX LISA 2012). Choose one resource and identify an observable sign of utilization, saturation, or errors that would test a bottleneck hypothesis. [Individual talk](https://www.youtube.com/watch?v=abLan0aXJkw)

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read the beginning of §2 of O’Neil et al.’s *LSM-tree* paper. Use its two-component example to trace when a logical update consumes memory and when disk traffic occurs. [LSM-tree, PDF pp. 4–7](https://www.cs.umb.edu/~poneil/lsmtree.pdf#page=4)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read *Bigtable* §7, the setup and single-tablet-server benchmarks. Record the workloads, units, and controlled conditions before interpreting the results. [Bigtable, PDF pp. 8–10](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang.pdf#page=8)

  **My notes or work** — _Write here or link to the requested work._

- [ ] Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 3, **printed pp. 83–85**, “Comparing B-Trees and LSM-Trees”. List one measured cost likely to rise when compaction competes with foreground traffic. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch03.html)

  **My notes or work** — _Write here or link to the requested work._

### Apply it to AtlasDB

- [ ] For read-heavy, write-heavy, mixed, and scan-heavy runs, predict one bottleneck and name the counter or profile that could contradict you. Choose one tuning variable for the next experiment. Keep the other settings fixed and plan at least five repetitions.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Build a benchmark runner with repeatable workloads and recorded settings. Add CPU and memory profiling and controls for write batching, memtable size, and block size.

- [ ] Keep key generation and workload mix reproducible across parameter comparisons. Save the run configuration with each profile.

### Starter files and interfaces

- [ ] [Workload runner](../../code/benchmarks/workload.go) — Implement `Run` and apply `Settings` to batching, memtable/block sizes and profile capture. Preserve raw observations for each repetition.
- [ ] [Benchmark entry point](../../code/cmd/atlasbench/main.go) — Expose the workload settings through the command and exercise all four mixes in [BenchmarkParameterSweep](../../code/benchmarks/workload_test.go).
- [ ] [Run script starter](../../code/benchmarks/run.sh) — Record the exact command, controls, and raw output paths for at least five repetitions.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 46 evaluation record](../docs/benchmarks/week46.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Benchmark read-heavy, write-heavy, mixed, and scan-heavy workloads. Run each experiment at least five times. Change one parameter per comparison and keep the individual results so run-to-run variation is visible.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Use the profiles and measured throughput or latency to identify a dominant bottleneck. Compare the cost expected from the data structure with costs attributable to the implementation.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

- [ ] Define each workload, the baseline, the parameter change, and the predicted effect.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Cite the repeated measurements and CPU or memory profile behind the proposed tuning decision.

  **My answer or report section** — _Write here or link to your explanation._

### Defend without notes

- [ ] What result led you to the bottleneck and which competing explanation did you check?

  **My answer or report section** — _Write here or link to your explanation._

- [ ] How would you tell whether a tuning change removed work or moved it to another component?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] A repeatable workload runner, CPU and memory profiles, and configurable write batching, memtable size, and block size.

- [ ] [Workload and tuning decision](../docs/decisions/week46-engine-tuning.md) — Define each workload, the baseline, the parameter change, and the predicted effect. Cite the repeated measurements and CPU or memory profile behind the proposed tuning decision.

- [ ] [Week 46 evaluation record](../docs/benchmarks/week46.md) — Record the setup, observations, and verdict for the cases in the [evaluation guide](evaluate.md).

## Tutor record

[Week 46 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Define comparable workloads | Unassessed | | |
| Isolate tuning variables | Unassessed | | |
| Interpret repetition and profiles | Unassessed | | |
| Defend a tuning decision | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week46/assignment.md` and the linked work.”
