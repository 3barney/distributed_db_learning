package asyncstore_test

import "testing"

func TestStaleReadAfterAcknowledgedWrite(t *testing.T) {
	t.Skip("TODO: hold the copy, complete a write on the left, and record a subsequent right-hand read")
}

func TestConflictingWritesAcrossPartition(t *testing.T) {
	t.Skip("TODO: write the same key on both replicas, heal the link, and record the chosen delivery order")
}
