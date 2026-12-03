// Package wal defines the Week 11 append, durability, and recovery boundary.
package wal

import (
	"io"

	"atlasdb/internal/storage/codec"
)

// File permits tests to control partial writes and persistence barriers.
type File interface {
	io.ReaderAt
	io.WriterAt
	io.Closer
	Sync() error
	Truncate(size int64) error
}

type Log struct {
	// TODO: define file ownership, append position, and framing limits.
}

// ReplayResult identifies a valid prefix and distinguishes an incomplete tail.
// Corruption and I/O failures are returned as errors by Replay.
type ReplayResult struct {
	ValidBytes    int64
	TruncatedTail bool
}

func Open(path string, maxFrameBytes uint32) (*Log, error) {
	panic("TODO: open a log and determine its size")
}

func OpenFile(file File, size int64, maxFrameBytes uint32) (*Log, error) {
	panic("TODO: attach a testable file and determine the recoverable prefix")
}

func (l *Log) Append(record codec.Record) (offset int64, err error) {
	panic("TODO: append one checked record and return its starting offset")
}

func (l *Log) Flush() error {
	panic("TODO: complete the required persistence barrier")
}

func (l *Log) Replay(visit func(offset int64, record codec.Record) error) (ReplayResult, error) {
	panic("TODO: replay complete records and apply the documented tail policy")
}

func (l *Log) ReadAt(offset int64) (codec.Record, error) {
	panic("TODO: read the checked record at an indexed offset")
}

func (l *Log) Close() error {
	panic("TODO: release the log file")
}
