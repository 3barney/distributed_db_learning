# Evaluate · Cluster metadata and placement

> **Predict before checking.** After every node restarts, which observation would falsify the claim that all nodes loaded the operator’s placement?

1. Restart every node and record its loaded epoch, shard ownership, and replica placement. Compare each observation to the saved operator configuration.
2. Send requests for an older epoch to a server. Record its response and inspect the intended and stale owners. Require a safe rejection or redirection and no write by an unauthorized owner.

Record the conditions, observations, and outcome in your [Week 42 evaluation record](../docs/benchmarks/week42.md).
