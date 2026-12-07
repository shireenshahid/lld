package storage

import (
	"errors"
	"fmt"
)

var ErrNoInvoice = errors.New("no invoice for this order")

type InvoiceService struct {
	store FileStore
}

func NewInvoiceService(store FileStore) *InvoiceService {
	return &InvoiceService{store: store}
}

// Publish stores the invoice, replacing any previous version.
func (s *InvoiceService) Publish(orderID int64, pdf []byte) error {
	return s.store.Save(invoiceName(orderID), pdf)
}

func (s *InvoiceService) Get(orderID int64) ([]byte, error) {
	return loadInvoice(s.store, orderID)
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

// Withdraw removes the invoice. Safe to call more than once.
func (s *InvoiceService) Withdraw(orderID int64) error {
	return s.store.Delete(invoiceName(orderID))
}

// InvoiceDownloads serves invoices to customers. It only needs read access,
// so it also works with the archive.
type InvoiceDownloads struct {
	reader FileReader
}

func NewInvoiceDownloads(reader FileReader) *InvoiceDownloads {
	return &InvoiceDownloads{reader: reader}
}

func (d *InvoiceDownloads) Get(orderID int64) ([]byte, error) {
	return loadInvoice(d.reader, orderID)
}

func loadInvoice(r FileReader, orderID int64) ([]byte, error) {
	pdf, err := r.Load(invoiceName(orderID))
	if errors.Is(err, ErrNotFound) {
		return nil, ErrNoInvoice
	}
	return pdf, err
}

func invoiceName(orderID int64) string {
	return fmt.Sprintf("invoice-%d.pdf", orderID)
}
