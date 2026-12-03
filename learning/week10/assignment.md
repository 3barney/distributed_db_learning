# Week 10 assignment · File I/O and binary serialization

Check each task as you finish it. Write in the spaces provided or link to the section of your report that contains the answer. Leave unfinished checks open for review.

[Study checklist](README.md) · [Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md)

[Start a Socratic session](tutor.md) · [Resume at the saved question](#session-handoff) · [Record evidence](#evidence-log)

<details>
<summary>Seven-day study plan · 13 hours</summary>

- **Day 1 · 2h** — Read about files, offsets, buffering, and partial reads and writes.
- **Day 2 · 2h** — Map the curriculum record fields onto byte offsets. Choose and document byte order and checksum coverage.
- **Day 3 · 2h** — Write a binary record encoder and a streaming file writer.
- **Day 4 · 2h** — Write the decoder and a file iterator that reads one record at a time.
- **Day 5 · 2h** — Test truncated headers and payloads, incorrect lengths, CRC mismatches, zero-length keys, and large values.
- **Day 6 · 2h** — Fuzz the decoder with arbitrary bytes. Preserve a failing input and document error behavior if one appears.
- **Day 7 · 1h** — Publish the record-format specification and explain what a partial final write means to a reader.

</details>

## Reading and preparation

### Watch

- [ ] Watch the page- and tuple-layout portions of [CMU 15-445, Fall 2025, Lecture 3 · Database Storage I](https://www.youtube.com/watch?v=PRLXdIMJhOg). Sketch one fixed-length field and one variable-length field. Identify the metadata a reader needs to find the second record.

  **My notes or work** — _Write here or link to the requested work._

### Read

- [ ] Read [OSTEP v1.10, “Interlude: Files and Directories”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-intro.pdf), chapter 39, chapter-PDF pp. 2–9. Track the file descriptor and current offset through open, read, write, and seek. Reopen the example at a saved offset and explain what the next read should consume.

  **My notes or work** — _Write here or link to the requested work._

- [ ] Read [OSTEP v1.10, “File System Implementation”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-implementation.pdf), chapter 40, chapter-PDF pp. 10–13 on read and write access paths and buffering. Mark where a logical file offset becomes a block request and where a write may remain buffered.

  **My notes or work** — _Write here or link to the requested work._

### Before you code

- [ ] Sketch two Week 10 records, label fixed-width lengths, payload, endianness, and CRC32 coverage. Compare one fixed-width integer with a variable-length encoding. Mark the reader’s last trustworthy boundary after a short header, a short payload, or a bad checksum.

  **My notes or work** — _Write here or link to the requested work._

## Implementation

- [ ] Implement the record codec. Encode length (`uint32`), type (`uint8`), key length (`uint32`), value length (`uint32`), variable payload, and CRC32 (`uint32`) in that order. Specify whether the length includes framing and what bytes feed CRC32.

- [ ] Build a file writer and a reader that iterates without loading the entire file. Specify the result of reaching a clean end of file versus encountering an incomplete record.

- [ ] Validate relationships among lengths before using them to allocate or split a payload. Exercise partial reads and writes at field boundaries.

### Starter files and interfaces

- [ ] [Record and stream contracts](../../code/internal/storage/codec/record.go) — Fill in `Encode`, `Decode`, `Reader.Next`, and `Writer.Append`. Specify frame lengths, byte order, checksum coverage, offset semantics, and the maximum accepted frame size.
- [ ] [Codec tests and fuzz target](../../code/internal/storage/codec/record_test.go) — Complete round-trip and damaged-frame checks, then seed and implement `FuzzDecode`.

**My changed files and symbols** — _Link to your implementation and the tests or benchmarks you completed._

## Evaluation

Record results in the [Week 10 evaluation record](../docs/benchmarks/week10.md). For each check below, give your observation or point to the row, trace, or run that shows it.

- [ ] Round-trip multiple records in sequence, including zero-length keys and large values. Compare decoded fields and offsets to the expected layout.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Test truncated headers, truncated payloads, incorrect lengths, and CRC mismatches. For each, record the reader’s offset and observed result.

  **Result or evidence** — _Write here or link to the relevant result._

- [ ] Fuzz the decoder with arbitrary bytes. Retain reproducible inputs for failures and recheck them after a fix.

  **Result or evidence** — _Write here or link to the relevant result._

## Written and oral explanations

Prepare each answer using your implementation and results, then rehearse with your notes closed.

- [ ] Why does this stream need framing? Trace how the decoder finds the second record when the first has a variable-size payload.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] What can a reader determine if a process dies halfway through writing a record? Distinguish incomplete input, checksum failure, and a clean end of file.

  **My answer or report section** — _Write here or link to your explanation._

- [ ] Which parts of the record are portable across machines, and what must another reader know to interpret them?

  **My answer or report section** — _Write here or link to your explanation._

## Deliverables

- [ ] Submit the record encoder, streaming file writer and iterator, boundary tests, and decoder fuzz target.

- [ ] [Binary record format and streaming decoder](../docs/architecture/week10-record-format.md) — Specify field widths and order, byte order, length semantics, payload layout, CRC coverage, and the decoder’s partial-input behavior.

- [ ] [Week 10 evaluation record](../docs/benchmarks/week10.md) — Report the required boundary and corruption cases, zero-length and large inputs, arbitrary-byte fuzz results, and any retained failing case.

## Tutor record

[Week 10 tutor guide](tutor.md) · [Level definitions](../tutor.md#score-demonstrated-skills) · [Year progress record](../progress.md)

Record observed work here as the session proceeds. Start each skill unassessed. The default target is 4/5, or 5/5 when the learner requests full mastery. Give each check its own evidence ID. Link to work already submitted above.

### Skill map

| Skill | Earned level | Check IDs, including delayed recall | Final oral check |
| --- | --- | --- | --- |
| Framing and offsets | Unassessed | | |
| Length and byte-order validation | Unassessed | | |
| Streaming reads and writes | Unassessed | | |
| CRC and failure reporting | Unassessed | | |
| Decoder fuzzing | Unassessed | | |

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

When ready, ask me to review your submission by sending “Review `learning/week10/assignment.md` and the linked work.”
