// Package replication defines Raft's append and heartbeat messages.
package replication

import raftlog "atlasdb/internal/raft/log"

type AppendEntries struct {
	Term                      uint64
	LeaderID                  string
	PrevLogIndex, PrevLogTerm uint64
	Entries                   []raftlog.Entry
	LeaderCommit              uint64
}

type AppendReply struct {
	Term    uint64
	Success bool
}

type Progress struct {
	NextIndex, MatchIndex uint64
}
