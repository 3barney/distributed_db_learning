# Read · File I/O and binary serialization

> **Predict before the reading.** For a zero-length key and a three-byte value, what total record width do you predict from the assigned field layout?

## Watch

- Watch the page- and tuple-layout portions of [CMU 15-445, Fall 2025, Lecture 3 · Database Storage I](https://www.youtube.com/watch?v=PRLXdIMJhOg). Sketch one fixed-length field and one variable-length field. Identify the metadata a reader needs to find the second record.

## Read

- Read [OSTEP v1.10, “Interlude: Files and Directories”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-intro.pdf), chapter 39, chapter-PDF pp. 2–9. Track the file descriptor and current offset through open, read, write, and seek. Reopen the example at a saved offset and explain what the next read should consume.
- Read [OSTEP v1.10, “File System Implementation”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-implementation.pdf), chapter 40, chapter-PDF pp. 10–13 on read and write access paths and buffering. Mark where a logical file offset becomes a block request and where a write may remain buffered.

## Before you code

Sketch two Week 10 records, label fixed-width lengths, payload, endianness, and CRC32 coverage. Compare one fixed-width integer with a variable-length encoding. Mark the reader’s last trustworthy boundary after a short header, a short payload, or a bad checksum.

[Week 10 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
