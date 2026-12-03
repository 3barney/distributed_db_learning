package sstable

import (
	"io"

	"atlasdb/internal/storage"
)

type Options struct {
	BlockBytes int
	BitsPerKey int // Zero disables building a filter.
}

type BlockHandle struct {
	Offset uint64
	Length uint64
}

type Footer struct {
	Version uint32
	Index   BlockHandle
	Filter  BlockHandle
}

type Writer struct {
	// TODO: keep the destination, active data block, and pending metadata here.
}

func NewWriter(dst io.Writer, opts Options) (*Writer, error) {
	panic("TODO: start an immutable table")
}

func (w *Writer) Add(entry storage.Entry) error {
	panic("TODO: accept sorted records into length-prefixed checksummed blocks")
}

func (w *Writer) Finish() error {
	panic("TODO: finish the last block and emit the versioned footer")
}

type Reader struct {
	// TODO: store the reader, validated metadata, and Week 15 index here.
}

func Open(src io.ReaderAt, size int64, useBloom bool) (*Reader, error) {
	panic("TODO: open an SSTable and validate the footer")
}

func (r *Reader) Lookup(key []byte, at uint64) (storage.Entry, bool, error) {
	panic("TODO: look up an exact internal record at the given sequence")
}

func (r *Reader) Entries(start, end []byte) (storage.EntryIterator, error) {
	panic("TODO: read and verify an ordered stream of internal records")
}

var _ storage.Source = (*Reader)(nil)
