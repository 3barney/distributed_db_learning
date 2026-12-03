package wal

import "testing"

func TestWriteAndFlushBoundaries(t *testing.T) {
	t.Skip("TODO: use a File test double to fail at header, payload, checksum, and before or after sync; reopen a fresh instance")
}

func TestReplayPrefix(t *testing.T) {
	t.Skip("TODO: distinguish clean EOF, truncated tail, and checksum failure and compare replay with acknowledged durable records")
}
