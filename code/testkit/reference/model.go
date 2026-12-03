// Package reference holds the learner's simple single-node correctness oracle.
package reference

type Model struct {
	// TODO: choose an independent in-memory representation.
}

func (m *Model) Get(key []byte) ([]byte, bool) {
	panic("TODO: model presence and value independently of the database implementation")
}

func (m *Model) Put(key, value []byte) {
	panic("TODO: model a successful overwrite")
}

func (m *Model) Delete(key []byte) {
	panic("TODO: model removal of a key")
}
