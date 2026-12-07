package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type DiskStore struct {
	Dir string
}

var _ FileStore = (*DiskStore)(nil)

func (d *DiskStore) Save(name string, data []byte) error {
	return os.WriteFile(filepath.Join(d.Dir, name), data, 0o644)
}

func (d *DiskStore) Load(name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(d.Dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	return data, err
}

func (d *DiskStore) Delete(name string) error {
	err := os.Remove(filepath.Join(d.Dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
