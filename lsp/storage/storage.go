package storage

import "errors"

var ErrNotFound = errors.New("file not found")

// FileReader loads files by name.
//
// Load returns an error wrapping ErrNotFound if the file doesn't exist.
// The returned slice is a copy and can be modified by the caller.
type FileReader interface {
	Load(name string) ([]byte, error)
}

// FileStore is a FileReader that can also save and delete files.
//
// Save overwrites existing files and keeps its own copy of data.
// Delete on a missing file is a no-op.
type FileStore interface {
	FileReader
	Save(name string, data []byte) error
	Delete(name string) error
}
