package storage

import (
	"bytes"
	"fmt"
)

// MemoryStore is an in-memory FileStore, mainly for tests.
type MemoryStore struct {
	files map[string][]byte
}

var _ FileStore = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{files: make(map[string][]byte)}
}

func (m *MemoryStore) Save(name string, data []byte) error {
	m.files[name] = bytes.Clone(data)
	return nil
}

func (m *MemoryStore) Load(name string) ([]byte, error) {
	data, ok := m.files[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	return bytes.Clone(data), nil
}

func (m *MemoryStore) Delete(name string) error {
	delete(m.files, name)
	return nil
}
