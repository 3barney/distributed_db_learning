// Package appendkv is the Week 12 v0.1 single-writer database.
package appendkv

import (
	"io"

	"atlasdb/internal/algolab/hashtable"
	"atlasdb/internal/storage/wal"
)

type DB struct {
	log     *wal.Log
	offsets *hashtable.Table[int64]
}

func Open(path string) (*DB, error) {
	panic("TODO: open the persistent log and rebuild the latest-offset index")
}

func (db *DB) Put(key, value []byte) error {
	panic("TODO: record a value under the single-writer durability contract")
}

func (db *DB) Get(key []byte) ([]byte, bool, error) {
	panic("TODO: retrieve the latest live value using the offset index")
}

func (db *DB) Delete(key []byte) error {
	panic("TODO: persist a deletion and update the index")
}

func (db *DB) Close() error {
	panic("TODO: release the database resources")
}

// Run is the v0.1 command-session boundary. RESTART closes and reopens the same path.
func Run(path string, input io.Reader, output io.Writer) error {
	panic("TODO: handle PUT, GET, DELETE, and RESTART commands")
}
