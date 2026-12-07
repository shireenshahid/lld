// Package lsp is the "before" version for the Liskov Substitution exercise.
// Every store compiles as a FileStore, but not every store keeps the
// FileStore contract. Find out which rules each one breaks.
package lsp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrNotFound = errors.New("file not found")

// FileStore stores files by name.
//
// Contract: every implementation must follow these rules.
//   - Save stores data under name. If a file with that name exists, it is replaced.
//   - Load returns the data saved under name, or an error wrapping ErrNotFound.
//   - Load returns a copy: changing the returned slice must not change the stored file.
//   - Delete removes the file. Deleting a file that doesn't exist is not an error.
type FileStore interface {
	Save(name string, data []byte) error
	Load(name string) ([]byte, error)
	Delete(name string) error
}

// ---------- DiskStore: production. Follows the contract (the reference). ----------

type DiskStore struct{ Dir string }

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

// ---------- MemoryStore: used in tests ----------

type MemoryStore struct{ files map[string][]byte }

func NewMemoryStore() *MemoryStore { return &MemoryStore{files: map[string][]byte{}} }

func (m *MemoryStore) Save(name string, data []byte) error {
	m.files[name] = data
	return nil
}

func (m *MemoryStore) Load(name string) ([]byte, error) {
	data, ok := m.files[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	return data, nil
}

func (m *MemoryStore) Delete(name string) error {
	delete(m.files, name)
	return nil
}

// ---------- CloudStore: simulates an S3-style bucket ----------

type CloudStore struct{ objects map[string][]byte }

func NewCloudStore() *CloudStore { return &CloudStore{objects: map[string][]byte{}} }

func (c *CloudStore) Save(name string, data []byte) error {
	if _, exists := c.objects[name]; exists {
		return fmt.Errorf("object %q already exists", name)
	}
	c.objects[name] = append([]byte(nil), data...)
	return nil
}

func (c *CloudStore) Load(name string) ([]byte, error) {
	data, ok := c.objects[name]
	if !ok {
		return nil, nil
	}
	return append([]byte(nil), data...), nil
}

func (c *CloudStore) Delete(name string) error {
	if _, ok := c.objects[name]; !ok {
		return fmt.Errorf("object %q does not exist", name)
	}
	delete(c.objects, name)
	return nil
}

// ---------- ArchiveStore: invoices from the old system, read-only ----------

type ArchiveStore struct{ files map[string][]byte }

func (a *ArchiveStore) Save(name string, data []byte) error {
	panic("archive is read-only")
}

func (a *ArchiveStore) Load(name string) ([]byte, error) {
	data, ok := a.files[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	return append([]byte(nil), data...), nil
}

func (a *ArchiveStore) Delete(name string) error {
	return nil // nothing to do
}

// ---------- The code that uses a FileStore ----------
// Written against the contract. It works correctly with DiskStore.

var ErrNoInvoice = errors.New("no invoice for this order")

type InvoiceService struct{ store FileStore }

func NewInvoiceService(store FileStore) *InvoiceService { return &InvoiceService{store: store} }

func invoiceName(orderID int64) string { return fmt.Sprintf("invoice-%d.pdf", orderID) }

// Publish saves the invoice. Publishing again (after a correction) replaces it.
func (s *InvoiceService) Publish(orderID int64, pdf []byte) error {
	return s.store.Save(invoiceName(orderID), pdf)
}

// Get returns the invoice, or ErrNoInvoice if none was published.
func (s *InvoiceService) Get(orderID int64) ([]byte, error) {
	pdf, err := s.store.Load(invoiceName(orderID))
	if errors.Is(err, ErrNotFound) {
		return nil, ErrNoInvoice
	}
	return pdf, err
}

// Preview returns the invoice with "DRAFT" stamped over the first bytes.
func (s *InvoiceService) Preview(orderID int64) ([]byte, error) {
	pdf, err := s.Get(orderID)
	if err != nil {
		return nil, err
	}
	copy(pdf, "DRAFT")
	return pdf, nil
}

// Withdraw removes the invoice, e.g. when an order is cancelled. Safe to call twice.
func (s *InvoiceService) Withdraw(orderID int64) error {
	return s.store.Delete(invoiceName(orderID))
}
