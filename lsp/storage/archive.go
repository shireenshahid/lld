package storage

import (
	"bytes"
	"fmt"
)

// ArchiveStore is a read-only store for invoices from the old system.
type ArchiveStore struct {
	files map[string][]byte
}

var _ FileReader = (*ArchiveStore)(nil)

func NewArchiveStore(files map[string][]byte) *ArchiveStore {
	a := &ArchiveStore{files: make(map[string][]byte, len(files))}
	for name, data := range files {
		a.files[name] = bytes.Clone(data)
	}
	return a
}

func (a *ArchiveStore) Load(name string) ([]byte, error) {
	data, ok := a.files[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	return bytes.Clone(data), nil
}
