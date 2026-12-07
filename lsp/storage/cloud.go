package storage

import (
	"bytes"
	"fmt"
)

// CloudStore simulates an S3-style bucket.
type CloudStore struct {
	objects map[string][]byte
}

var _ FileStore = (*CloudStore)(nil)

func NewCloudStore() *CloudStore {
	return &CloudStore{objects: make(map[string][]byte)}
}

func (c *CloudStore) Save(name string, data []byte) error {
	c.objects[name] = bytes.Clone(data)
	return nil
}

func (c *CloudStore) Load(name string) ([]byte, error) {
	data, ok := c.objects[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	return bytes.Clone(data), nil
}

func (c *CloudStore) Delete(name string) error {
	delete(c.objects, name)
	return nil
}
