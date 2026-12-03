# Read · Write-ahead logging and crash consistency

> **Predict before the reading.** With A acknowledged and only B’s header written at the crash, what recovered prefix do you predict?

## Watch

- Watch the write-ahead logging and checkpoint portions of [CMU 15-445, Fall 2025, Lecture 21 · Database Logging](https://www.youtube.com/watch?v=CedEy54pe3g). Draw a timeline with log append, sync, data update, and acknowledgment. Mark what each crash boundary could leave on disk.

## Read

- Read Mohan et al. (1992), *ARIES*, PDF pp. 1–3 for the problem and pp. 16–19 for §3, the recovery overview. Distinguish the jobs of analysis, redo, and undo. Circle the parts that apply to AtlasDB’s append-and-replay WAL. [ARIES paper](https://web.eecs.umich.edu/~prabal/teaching/resources/eecs582/mohan92aries.pdf)
- Read [OSTEP v1.10, “Interlude: Files and Directories”](https://pages.cs.wisc.edu/~remzi/OSTEP/file-intro.pdf), chapter 39, chapter-PDF pp. 11–13, focusing on §39.7 and the fsync example. Identify the persistence barrier and the assumption the authors make about the storage stack.

## Before you code

Trace a torn final record alongside a complete flushed record. State the replay decision for both and distinguish a process kill from a loss of power. Record which boundary your failure-injection tests exercise and which durability assumptions they leave untested.

[Week 11 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
