# Evaluate · Retries, request identity, and idempotency

> **Predict before checking.** After failing the leader, send the same request identity twice more. What effect count and reply pattern do you predict for this one logical request?

1. Use a CAS with a known initial value, or an increment in the test state machine. Let the first attempt commit and apply, suppress its response, and retry with the original identity. Check the returned result, mutation count, and final value.
2. Change leaders between attempts. Compare the repeated request with a new request carrying the same arguments and a new sequence number. Save the client ID, sequence, leader, and observed result for each attempt.

Record the conditions, observations, and outcome in your [Week 35 evaluation record](../docs/benchmarks/week35.md).
