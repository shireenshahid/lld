package main

import (
	"fmt"
	"log"
	"os"

	"lld/lsp/storage"
)

func main() {
	dir, err := os.MkdirTemp("", "invoices")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	stores := map[string]storage.FileStore{
		"disk":   &storage.DiskStore{Dir: dir},
		"memory": storage.NewMemoryStore(),
		"cloud":  storage.NewCloudStore(),
	}
	for _, name := range []string{"disk", "memory", "cloud"} {
		fmt.Printf("== %s\n", name)
		if err := run(storage.NewInvoiceService(stores[name])); err != nil {
			log.Fatalf("%s: %v", name, err)
		}
	}

	fmt.Println("== archive")
	archive := storage.NewArchiveStore(map[string][]byte{
		"invoice-7.pdf": []byte("INVOICE #7 EUR 12.10"),
	})
	downloads := storage.NewInvoiceDownloads(archive)
	for _, id := range []int64{7, 8} {
		pdf, err := downloads.Get(id)
		fmt.Printf("get %d: %q %v\n", id, pdf, err)
	}
}

func run(svc *storage.InvoiceService) error {
	if err := svc.Publish(42, []byte("INVOICE #42 EUR 48.00")); err != nil {
		return err
	}
	if err := svc.Publish(42, []byte("INVOICE #42 EUR 48.40")); err != nil {
		return err
	}

	preview, err := svc.Preview(42)
	if err != nil {
		return err
	}
	pdf, err := svc.Get(42)
	if err != nil {
		return err
	}
	fmt.Printf("preview: %q\n", preview)
	fmt.Printf("get:     %q\n", pdf)

	if err := svc.Withdraw(42); err != nil {
		return err
	}
	if err := svc.Withdraw(42); err != nil {
		return err
	}
	_, err = svc.Get(42)
	fmt.Printf("after withdraw: %v\n", err)
	return nil
}
