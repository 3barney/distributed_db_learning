package codec

import "testing"

func TestRecordStream(t *testing.T) {
	t.Skip("TODO: round-trip multiple frames including zero-length keys and large values and check frame offsets")
}

func TestMalformedRecords(t *testing.T) {
	t.Skip("TODO: exercise partial reads/writes, truncated headers and payloads, invalid lengths, and checksum failures")
}

func FuzzDecode(f *testing.F) {
	f.Skip("TODO: seed a fuzz target with valid and malformed frames, then call f.Fuzz with a byte-slice input")
}
