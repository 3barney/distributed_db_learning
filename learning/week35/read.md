# Read · Retries, request identity, and idempotency

> **Predict before the reading.** Client M sends a CAS on x and receives no reply. Which two server histories would both explain that one timeout?

## Watch

Focus on the RPC retry discussion. Stop at a lost response and draw two server histories compatible with the same client timeout. [MIT 6.824, Lecture 2 · RPC and Threads](https://www.youtube.com/watch?v=gA4YXUJX7t8)

## Read and annotate

1. Read “Key/value server with dropped messages” in Lab 2 and “Part B: Key/value service without snapshots” in Lab 4. Identify why a retried request can have an ambiguous outcome, then specify how AtlasDB’s client ID and request sequence number distinguish a replay. [MIT 6.5840, Lab 2 · Key/Value Server](https://pdos.csail.mit.edu/6.5840/labs/lab-kvsrv1.html) · [MIT 6.5840, Lab 4 · Fault-tolerant Key/Value Service](https://pdos.csail.mit.edu/6.5840/labs/lab-kvraft1.html)
2. Read §6.3, printed pp. 69–72. Trace a client’s repeated conditional update through a leader change. Identify the response and identity information the new leader needs. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=86)

## Before you code

Draw both possibilities for a timeout, with the original command applied in only one. Mark invocation, commitment, application, and client response, then state the evidence needed to return the original outcome on retry.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
