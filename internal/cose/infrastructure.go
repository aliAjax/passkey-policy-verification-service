package cose

type KeyStore interface {
	Put(string, []byte) error
	Get(string) ([]byte, error)
}
type MemoryKeyStore struct{ values map[string][]byte }

func NewMemoryKeyStore() *MemoryKeyStore { return &MemoryKeyStore{values: map[string][]byte{}} }
func (s *MemoryKeyStore) Put(k string, v []byte) error {
	s.values[k] = append([]byte(nil), v...)
	return nil
}
func (s *MemoryKeyStore) Get(k string) ([]byte, error) {
	return append([]byte(nil), s.values[k]...), nil
}
