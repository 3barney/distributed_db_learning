# Week 10 study checklist

**File I/O and binary serialization** · Phase I

**13 hours**

- [ ] **Day 1 · 2h** — Read about files, offsets, buffering, and partial reads and writes.
- [ ] **Day 2 · 2h** — Map the curriculum record fields onto byte offsets. Choose and document byte order and checksum coverage.
- [ ] **Day 3 · 2h** — Write a binary record encoder and a streaming file writer.
- [ ] **Day 4 · 2h** — Write the decoder and a file iterator that reads one record at a time.
- [ ] **Day 5 · 2h** — Test truncated headers and payloads, incorrect lengths, CRC mismatches, zero-length keys, and large values.
- [ ] **Day 6 · 2h** — Fuzz the decoder with arbitrary bytes. Preserve a failing input and document error behavior if one appears.
- [ ] **Day 7 · 1h** — Publish the record-format specification and explain what a partial final write means to a reader.

## Study guides

[Weekly Socratic tutor](tutor.md) · [Skill map and saved session](assignment.md#tutor-record)

[Read](read.md) · [Code](code.md) · [Evaluate](evaluate.md) · [Explain](explain.md) · [Assignment](assignment.md)

## Deliverables

- Submit the record encoder, streaming file writer and iterator, boundary tests, and decoder fuzz target.
- [Binary record format and streaming decoder](../docs/architecture/week10-record-format.md) — Specify field widths and order, byte order, length semantics, payload layout, CRC coverage, and the decoder’s partial-input behavior.
- [Week 10 evaluation record](../docs/benchmarks/week10.md) — Report the required boundary and corruption cases, zero-length and large inputs, arbitrary-byte fuzz results, and any retained failing case.

[← Week 9](../week09/README.md) · [Year overview](../README.md) · [Week 11 →](../week11/README.md)
