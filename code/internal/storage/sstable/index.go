package sstable

type IndexEntry struct {
	FirstKey []byte
	Block    BlockHandle
}

type SparseIndex []IndexEntry

func (index SparseIndex) Candidate(key []byte) (BlockHandle, bool) {
	panic("TODO: choose the candidate block for a lookup key")
}

// ReadStats reports data-block accesses independently of index and filter reads.
type ReadStats struct {
	DataBlocksRead uint64
	FilterBytes    uint64
}

func (r *Reader) Stats() ReadStats {
	panic("TODO: expose filter size and observed data-block reads")
}
