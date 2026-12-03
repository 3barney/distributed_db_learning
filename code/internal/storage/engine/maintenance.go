package engine

import "atlasdb/internal/storage/compaction"

func (db *DB) RotateMemtable() error {
	panic("TODO: rotate a full memtable while retaining its readable contents")
}

func (db *DB) Flush() error {
	panic("TODO: synchronize an immutable table, publish metadata, then retire its log")
}

func (db *DB) Compact(plan compaction.Plan) error {
	panic("TODO: execute the merge, publish output and retire obsolete files")
}
