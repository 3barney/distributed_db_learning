# Explain · File I/O and binary serialization

> **Defend from memory.** How would your record reader distinguish a damaged complete record from a truncated final record under your format?

Use your implementation and evaluation results to prepare answers. Then work through the questions aloud with your notes closed.

1. Why does this stream need framing? Trace how the decoder finds the second record when the first has a variable-size payload.
2. What can a reader determine if a process dies halfway through writing a record? Distinguish incomplete input, checksum failure, and a clean end of file.
3. Which parts of the record are portable across machines, and what must another reader know to interpret them?

## Written submission

Specify field widths and order, byte order, length semantics, payload layout, CRC coverage, and the decoder’s partial-input behavior. Complete [Binary record format and streaming decoder](../docs/architecture/week10-record-format.md).

[Week checklist](README.md)
