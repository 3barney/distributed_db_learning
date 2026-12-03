// Package snapshot describes a checkpoint and its transfer between Raft peers.
package snapshot

// Image covers the applied prefix, including client outcomes needed for retries.
type Image struct {
	LastIncludedIndex, LastIncludedTerm uint64
	Data                                []byte
}

type InstallRequest struct {
	Term     uint64
	LeaderID string
	Image    Image
}

type InstallReply struct {
	Term uint64
}
