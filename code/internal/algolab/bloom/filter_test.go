package bloom

import "testing"

func TestMembershipRoundTrip(t *testing.T) {
	t.Skip("TODO: check shared bits and all inserted keys before and after serialization")
}

func TestFalsePositiveRates(t *testing.T) {
	t.Skip("TODO: use 100,000 present and 100,000 absent keys; compare predicted and observed rates for each configuration")
}
