# Evaluate · File I/O and binary serialization

> **Predict before checking.** For a valid two-record file truncated inside the second payload, what result and offset do you predict for the call after returning the first record?

1. Round-trip multiple records in sequence, including zero-length keys and large values. Compare decoded fields and offsets to the expected layout.
2. Test truncated headers, truncated payloads, incorrect lengths, and CRC mismatches. For each, record the reader’s offset and observed result.
3. Fuzz the decoder with arbitrary bytes. Retain reproducible inputs for failures and recheck them after a fix.

## Evidence to retain

Report the required boundary and corruption cases, zero-length and large inputs, arbitrary-byte fuzz results, and any retained failing case. Use the [Week 10 evaluation record](../docs/benchmarks/week10.md).

[Week checklist](README.md)
