# Evaluate · Threads, goroutines, locks, and races

> **Predict before checking.** When an empty queue is closed while two consumers wait, what completions do you predict under your declared shutdown policy?

- From `code/`, run the controlled racing case under `go test -race`. Identify both conflicting accesses and synchronization missing between them.
- Run `go test -race ./...` on the corrected workload. Record which paths the run actually exercised.
- Force both an empty-queue wait and a full-queue wait in separate runs. Initiate shutdown, collect completion from every worker, and account for any goroutine that remains blocked.

Use the [Week 21 evidence sheet](../docs/benchmarks/week21.md) to record the cases, observations, and conclusions.
