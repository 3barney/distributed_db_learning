# Read · Persistent Raft state

> **Predict before the reading.** A term-4 voter sends B a grant just before power loss. What choice at the storage boundary could allow C to collect a conflicting grant?

## Watch

Revisit the server-restart scenario. Interrupt it immediately after a follower votes and again after an append response. Write what the follower must remember in each case. [MIT 6.824, Lecture 6 · Fault Tolerance, Raft (1)](https://www.youtube.com/watch?v=64Zp3tzNbpE)

## Read and annotate

1. Read Figure 2, PDF p. 4, and §5.5, PDF p. 10. For RequestVote and AppendEntries, put the persistent update, reply, crash, and restart on a timeline. [Ongaro and Ousterhout, Raft, extended version (2014)](https://raft.github.io/raft.pdf#page=4)
2. Read §3.7–3.8, printed pp. 26–27. Make a recovery table for current term, voted-for candidate, log entries, application state, and per-follower progress. [Ongaro, Consensus: Bridging Theory and Practice (Stanford dissertation, 2014)](https://ongardie.net/var/blurbs/pubs/dissertation.pdf#page=43)
3. Read §2.5, printed pp. 7–8. List the information a Paxos acceptor must retain across a restart before it can safely send a response. [Lamport, Paxos Made Simple (2001)](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf#page=10)

## Before you code

For each RPC, identify the last safe crash point before acknowledging the request and what a restarted server can infer from durable state.

[Reading library](../docs/reading.md) · [Week checklist](README.md)
