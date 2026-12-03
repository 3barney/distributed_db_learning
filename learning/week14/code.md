# Code · SSTable construction

> **Trace before building.** How will the footer distinguish a block’s starting position from its byte length?

1. Build an immutable sorted-string-table writer with data blocks and length-prefixed records. State the expected input ordering and how you handle violations.
2. Write block checksums and a footer identifying metadata locations. Document field encodings, file-format version, and offsets relative to the file.
3. Build a reader that validates blocks and retrieves exact records. Exercise empty and edge blocks as well as lookups spanning adjacent blocks.

## Ready to evaluate

Submit the SSTable writer, reader, file-format specification, format fixtures, exact-read tests, and block-corruption checks.

[Evaluation guide](evaluate.md) · [Week checklist](README.md)

## Starter files

- Design the layout behind `BlockHandle` and `Footer`. Implement `NewWriter`, `Writer.Add`, `Writer.Finish`, `Open`, and the reader methods. Begin with direct reads of the sorted records. [SSTable writer and reader](../../code/internal/storage/sstable/table.go)
- Build a small known-format fixture before generating the 100,000-key table. Use `TestTableFormat` for exact reads and `TestCorruptBlock` for checksum detection. [Format tests](../../code/internal/storage/sstable/table_test.go)
