# Code · Storage-engine integration and benchmarks

> **Trace before building.** What iterator observation distinguishes a clean end of range from a read failure?

Prepare the atlasdb-v0.2 engine, stable storage API, benchmark commands, versioned format specifications, and milestone test evidence.

- Expose the storage contract below and define an Iterator contract, scan bounds, and error behavior. Keep client identity and routing in the later distributed layer.
- Document the on-disk fields, sizes or encodings, versions, and framing of each SSTable and manifest format you produce.
- Finish the v0.2 integration and provide repeatable commands for the specified workloads and recovery measurements.

The curriculum proposes this Go interface. The declarations below describe the boundary you will implement.

```go
type Mutation struct {
    Key    []byte
    Value  []byte
    Delete bool
}

type Engine interface {
    Get(key []byte) ([]byte, bool, error)
    Put(key, value []byte) error
    Delete(key []byte) error
    ApplyBatch(ops []Mutation) error
    Scan(start, end []byte) (Iterator, error)
    Close() error
}
```

## Starter files

- The editable `storage.Engine`, `Mutation`, and `Iterator` contracts live in one Go file. `engine.Open` and `*engine.DB` are the concrete entry points. The starter scan uses [start, end) and nil for an unbounded endpoint. [Storage contracts](../../code/internal/storage/storage.go) · [Engine implementation stubs](../../code/internal/storage/engine/engine.go)
- Connect `BenchmarkEngineWorkloads` and the benchmark command to the v0.2 engine. Add `TestEngineModel` and revisit the flush, compaction, and recovery scenarios before recording results. [Benchmark command](../../code/cmd/atlasbench/main.go) · [Engine test and benchmark entries](../../code/internal/storage/engine/engine_test.go) · [Reference model](../../code/testkit/reference/model.go)
