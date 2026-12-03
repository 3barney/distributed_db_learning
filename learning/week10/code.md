# Code · File I/O and binary serialization

> **Trace before building.** If Next receives the first two bytes of a record length in one read, what state must it retain to parse the rest of the frame?

## Starter files

- [Record and stream contracts](../../code/internal/storage/codec/record.go) — Fill in `Encode`, `Decode`, `Reader.Next`, and `Writer.Append`. Specify frame lengths, byte order, checksum coverage, offset semantics, and the maximum accepted frame size.
- [Codec tests and fuzz target](../../code/internal/storage/codec/record_test.go) — Complete round-trip and damaged-frame checks, then seed and implement `FuzzDecode`.

1. Implement the record codec. Encode length (`uint32`), type (`uint8`), key length (`uint32`), value length (`uint32`), variable payload, and CRC32 (`uint32`) in that order. Specify whether the length includes framing and what bytes feed CRC32.
2. Build a file writer and a reader that iterates without loading the entire file. Specify the result of reaching a clean end of file versus encountering an incomplete record.
3. Validate relationships among lengths before using them to allocate or split a payload. Exercise partial reads and writes at field boundaries.

## Ready to evaluate

Submit the record encoder, streaming file writer and iterator, boundary tests, and decoder fuzz target.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)
