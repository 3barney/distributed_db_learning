// Package codec defines the Week 10 streaming record format.
package codec

import "io"

// Record retains the logical data; the encoded frame also carries lengths and CRC32.
type Record struct {
	Type  uint8
	Key   []byte
	Value []byte
}

type Reader struct {
	// TODO: retain the source, next byte offset, and maximum permitted frame length.
}

type Writer struct {
	// TODO: retain the destination and next byte offset.
}

func Encode(record Record) ([]byte, error) {
	panic("TODO: encode frame length, type, key length, value length, payload, then CRC32")
}

func Decode(frame []byte) (Record, error) {
	panic("TODO: validate framing, bounded lengths, and checksum before decoding")
}

func NewReader(source io.Reader, maxFrameBytes uint32) *Reader {
	panic("TODO: configure a bounded streaming decoder")
}

// Next returns the starting offset of the attempted record.
func (r *Reader) Next() (record Record, offset int64, err error) {
	panic("TODO: read one frame and distinguish EOF, truncation, and corruption")
}

func NewWriter(destination io.Writer, initialOffset int64) *Writer {
	panic("TODO: initialize a stream writer at the supplied offset")
}

func (w *Writer) Append(record Record) (offset int64, err error) {
	panic("TODO: write one complete frame and return its starting offset")
}
