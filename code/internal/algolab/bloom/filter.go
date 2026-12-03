// Package bloom provides the Week 9 filter reused in Week 15 SSTables.
package bloom

type Filter struct {
	// TODO: define bit storage, hash count, and persistent format metadata.
}

func New(bits uint64, hashes uint32) (*Filter, error) {
	panic("TODO: validate parameters and allocate the filter")
}

func (f *Filter) Add(key []byte) {
	panic("TODO: record the derived bit positions")
}

func (f *Filter) MayContain(key []byte) bool {
	panic("TODO: query the derived bit positions")
}

func (f *Filter) MarshalBinary() ([]byte, error) {
	panic("TODO: serialize the filter and its required parameters")
}

func (f *Filter) UnmarshalBinary(data []byte) error {
	panic("TODO: decode and validate a persisted filter")
}
