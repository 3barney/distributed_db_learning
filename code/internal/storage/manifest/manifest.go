package manifest

import "io"

type Table struct {
	Name        string
	Level       int
	SmallestKey []byte
	LargestKey  []byte
	SizeBytes   uint64
}

type Manifest struct {
	Version    uint32
	Generation uint64
	LiveTables []Table
	ReplayLogs []string
}

func Encode(w io.Writer, m Manifest) error {
	panic("TODO: encode the versioned live-file metadata")
}

func Decode(r io.Reader) (Manifest, error) {
	panic("TODO: validate and decode the manifest")
}

func Load(directory string) (Manifest, error) {
	panic("TODO: locate the authoritative recoverable manifest")
}

func Publish(directory string, next Manifest) error {
	panic("TODO: durably publish the replacement live-file set")
}
