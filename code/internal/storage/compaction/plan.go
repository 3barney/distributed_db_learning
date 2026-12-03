package compaction

import (
	"atlasdb/internal/storage"
	"atlasdb/internal/storage/manifest"
)

type Plan struct {
	Inputs      []manifest.Table
	OutputLevel int
}

func Select(live []manifest.Table, seed manifest.Table) (Plan, error) {
	panic("TODO: select overlapping files by level and key range")
}

// RetainVersions receives one key's input versions, newest first. A nil
// oldestSnapshot means there are no active snapshots to preserve.
func RetainVersions(versions []storage.Entry, oldestSnapshot *uint64, keyMayExistOutsideInputs bool) []storage.Entry {
	panic("TODO: choose versions and tombstones safe to emit or discard")
}
