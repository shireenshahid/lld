package storage

import (
	"errors"
	"testing"
)

func TestInvoiceService(t *testing.T) {
	svc := NewInvoiceService(NewMemoryStore())

	if err := svc.Publish(42, []byte("INVOICE #42 EUR 48.00")); err != nil {
		t.Fatal(err)
	}
	if err := svc.Publish(42, []byte("INVOICE #42 EUR 48.40")); err != nil {
		t.Fatalf("republish: %v", err)
	}

	preview, err := svc.Preview(42)
	if err != nil {
		t.Fatal(err)
	}
	if string(preview) != "DRAFTCE #42 EUR 48.40" {
		t.Errorf("Preview = %q", preview)
	}

	got, err := svc.Get(42)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "INVOICE #42 EUR 48.40" {
		t.Errorf("Get after Preview = %q", got)
	}

	for i := 0; i < 2; i++ {
		if err := svc.Withdraw(42); err != nil {
			t.Fatalf("withdraw #%d: %v", i+1, err)
		}
	}
	if _, err := svc.Get(42); !errors.Is(err, ErrNoInvoice) {
		t.Errorf("Get after Withdraw: err = %v, want ErrNoInvoice", err)
	}
}

func TestInvoiceServiceMissing(t *testing.T) {
	svc := NewInvoiceService(NewMemoryStore())
	pdf, err := svc.Get(1)
	if !errors.Is(err, ErrNoInvoice) || pdf != nil {
		t.Errorf("Get = %q, %v; want nil, ErrNoInvoice", pdf, err)
	}
}

func TestInvoiceDownloads(t *testing.T) {
	archive := NewArchiveStore(map[string][]byte{
		"invoice-7.pdf": []byte("OLD INVOICE #7"),
	})
	d := NewInvoiceDownloads(archive)

	got, err := d.Get(7)
	if err != nil || string(got) != "OLD INVOICE #7" {
		t.Errorf("Get(7) = %q, %v", got, err)
	}
	if _, err := d.Get(8); !errors.Is(err, ErrNoInvoice) {
		t.Errorf("Get(8): err = %v, want ErrNoInvoice", err)
	}
}
