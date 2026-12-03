# Evaluate · Integrate Raft with your LSM engine

> **Predict before checking.** Run the same mutation with a crash just before local application and just after it, both before reply. What final effect count do you predict after recovery and retry?

1. Use one mutation with an observable repeated effect. Crash after the Raft entry commits and before state-machine application. On a separate run, crash after application and before the client reply. Recover, retry, and compare the applied index, client result, and logical state in both runs.
2. In a three-replica group, stop one replica and check that the other two progress. Isolate a minority and verify it cannot commit. Rejoin the failed follower, verify catch-up, check acknowledged data after supported restarts, and run the linearizability checker on recorded histories.

Record the conditions, observations, and outcome in your [Week 38 evaluation record](../docs/benchmarks/week38.md).
