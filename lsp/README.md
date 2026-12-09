# Liskov Substitution Principle (LSP)

> If code works with an interface, it must keep working whichever implementation you give it.

The compiler only checks that a type has the right methods. LSP is about what those methods *do*. Every implementation has to behave the way callers expect, and that expectation is the interface's **contract**. An implementation breaks LSP when it:

- **demands more** than the contract allows ("Save fails if the file already exists")
- **delivers less** than the contract promises ("Load returns `nil, nil` for a missing file")
- **surprises the caller** (panics, silently does nothing, shares memory it shouldn't)

In Go the contract lives in the interface's doc comment. You enforce it with a **contract test**: one test suite that runs against every implementation.

This folder stores PDF invoices through a `FileStore` interface, with four implementations:

| | File(s) | Design |
|---|---|---|
| **Before** | `all_in_one.go` | Four stores that all compile as `FileStore`, but only one keeps the contract |
| **After** | `storage/` + `cmd/invoices/main.go` | Every store keeps the contract, the read-only store implements a smaller interface, and a contract test checks them all |

Run the "after" version from the repo root with `go run ./lsp/cmd/invoices`. See the [root README](../README.md) for setup.

---

## The contract

```go
// FileStore stores files by name.
//
//   - Save stores data under name. If a file with that name exists, it is replaced.
//   - Load returns the data saved under name, or an error wrapping ErrNotFound.
//   - Load returns a copy: changing the returned slice must not change the stored file.
//   - Delete removes the file. Deleting a file that doesn't exist is not an error.
type FileStore interface {
	Save(name string, data []byte) error
	Load(name string) ([]byte, error)
	Delete(name string) error
}
```

`InvoiceService` was written against this contract, and each of its methods depends on one rule:

| Method | What it does | Rule it depends on |
|---|---|---|
| `Publish` | Saves the invoice; publishing again after a correction replaces it | Save replaces |
| `Get` | Returns the invoice, or `ErrNoInvoice` | Load returns `ErrNotFound` |
| `Preview` | Stamps "DRAFT" over the first bytes of what `Get` returns | Load returns a copy |
| `Withdraw` | Removes the invoice; safe to call twice | Deleting a missing file is fine |

`InvoiceService` has no bugs. Every problem below comes from a store that doesn't keep its side of the contract.

---

## Before: `all_in_one.go`

### `DiskStore`: correct

`DiskStore` is the reference. `os.WriteFile` replaces files, `os.ReadFile` returns new bytes every time, and a missing file is turned into `ErrNotFound` or ignored on delete.

### `CloudStore`: three broken rules

```go
func (c *CloudStore) Save(name string, data []byte) error {
	if _, exists := c.objects[name]; exists {
		return fmt.Errorf("object %q already exists", name)
	}
	...
}

func (c *CloudStore) Load(name string) ([]byte, error) {
	...
	if !ok {
		return nil, nil
	}
	...
}

func (c *CloudStore) Delete(name string) error {
	if _, ok := c.objects[name]; !ok {
		return fmt.Errorf("object %q does not exist", name)
	}
	...
}
```

| Rule broken | What happens in the shop |
|---|---|
| Save doesn't replace | The accountant corrects a wrong total and republishes. `Publish` fails and the customer keeps the **wrong invoice**. |
| Load returns `nil, nil` | The customer asks for an invoice that doesn't exist and gets an **empty PDF** instead of "no invoice". Nothing is logged. |
| Delete fails if missing | A cancellation is retried (or double-clicked). The second `Withdraw` fails, so the cancellation shows as **failed** even though it worked. |

Save and Delete both add a condition the contract doesn't have ("only if it doesn't exist yet" / "only if it exists"). That is called a **stronger precondition**.

### `MemoryStore`: shares memory with the caller

```go
func (m *MemoryStore) Save(name string, data []byte) error {
	m.files[name] = data
	return nil
}

func (m *MemoryStore) Load(name string) ([]byte, error) {
	data, ok := m.files[name]
	...
	return data, nil
}
```

A Go slice doesn't hold its bytes; it points at them. Storing or returning a slice copies only the pointer, so the map and the caller end up sharing the same bytes:

```
m.files["invoice-42.pdf"] ──┐
                            ├──►  [I][N][V][O][I][C][E][ ][#][4][2]...
pdf (in Preview)          ──┘
```

When `Preview` runs `copy(pdf, "DRAFT")`, it writes into the stored invoice:

```
MemoryStore Preview: "DRAFTCE #42 - total EUR 48.40"
MemoryStore Get:     "DRAFTCE #42 - total EUR 48.40"   ← the real invoice is damaged
```

`Save` has the same problem the other way round: if the caller reuses its buffer after saving, the stored file changes.

This one is easy to miss, because `MemoryStore` is the store used in tests. Tests using it would behave differently from production, which uses `DiskStore`.

### `ArchiveStore`: can't keep the contract at all

```go
func (a *ArchiveStore) Save(name string, data []byte) error {
	panic("archive is read-only")
}

func (a *ArchiveStore) Delete(name string) error {
	return nil // nothing to do
}
```

| Method | What happens in the shop |
|---|---|
| `Publish` → `Save` | The program **panics** and the whole shop goes down. |
| `Withdraw` → `Delete` | Returns success but does nothing. The order shows as cancelled, but the invoice can **still be downloaded**. |

There is no correct way to write these two methods. Returning an error breaks "Save stores data", and pretending it worked is a lie. The archive really can't save or delete, so the problem isn't the code inside the methods. The problem is that `ArchiveStore` claims to be a `FileStore` at all.

---

## After: `storage/`

### Split the interface

```go
// FileReader loads files by name.
type FileReader interface {
	Load(name string) ([]byte, error)
}

// FileStore is a FileReader that can also save and delete files.
type FileStore interface {
	FileReader
	Save(name string, data []byte) error
	Delete(name string) error
}
```

Each type promises only what it can actually do:

| File | Type | Implements | What changed |
|---|---|---|---|
| `disk.go` | `DiskStore` | `FileStore` | Nothing, it was already correct |
| `memory.go` | `MemoryStore` | `FileStore` | `bytes.Clone` on the way in (`Save`) and on the way out (`Load`) |
| `cloud.go` | `CloudStore` | `FileStore` | Save overwrites, Load returns `ErrNotFound`, Delete ignores missing files |
| `archive.go` | `ArchiveStore` | `FileReader` only | `Save` and `Delete` removed; the constructor copies its input |

### Callers ask for what they need

```go
// Publishes, corrects and withdraws invoices: needs to write.
func NewInvoiceService(store FileStore) *InvoiceService

// Customer downloads: only reads, so the archive works here too.
func NewInvoiceDownloads(reader FileReader) *InvoiceDownloads
```

Now the compiler stops the archive from being used where writing is needed:

```go
storage.NewInvoiceService(archive)
```

```
cannot use archive (variable of type *storage.ArchiveStore) as storage.FileStore value
in argument to storage.NewInvoiceService: *storage.ArchiveStore does not implement
storage.FileStore (missing method Delete)
```

The panic and the silent no-op can't happen anymore, because the code that would trigger them doesn't compile.

Splitting an interface so that types only promise what they can do is the next principle, Interface Segregation. LSP tells you something is wrong; splitting the interface is often how you fix it. The OCP exercise did the same thing: iDEAL can't refund, so it doesn't implement `Refunder`.

**LSP says don't promise what you can't do. ISP says don't ask for what you won't use.**

---

## The contract test

`contract_test.go` writes the rules down once and runs them against every store:

```go
func TestDiskStore(t *testing.T) {
	testFileStore(t, func(t *testing.T) FileStore {
		return &DiskStore{Dir: t.TempDir()}
	})
}

func TestMemoryStore(t *testing.T) {
	testFileStore(t, func(*testing.T) FileStore { return NewMemoryStore() })
}

func TestArchiveStore(t *testing.T) {
	testFileReader(t, func(_ *testing.T, files map[string][]byte) FileReader {
		return NewArchiveStore(files)
	})
}
```

`testFileReader` checks the `Load` rules. `testFileStore` runs those too (filling the store through `Save`), then checks overwrite, copying on save, empty files, delete, delete missing and delete twice.

Run against the old stores from `all_in_one.go`, it catches every bug described above:

```
--- FAIL: TestMemoryStore/reader/load_returns_copy      ← Preview damaging the invoice
--- FAIL: TestMemoryStore/save_copies_data              ← caller reusing its buffer
--- FAIL: TestCloudStore/reader/load_missing            ← the empty PDF
--- FAIL: TestCloudStore/overwrite                      ← corrections failing
--- FAIL: TestCloudStore/delete_missing                 ← double cancel failing
--- FAIL: TestCloudStore/delete_twice
```

`DiskStore` passes everything. When someone adds a new store later, a five-line test function tells them whether it can safely replace the others.

```bash
go test ./lsp/storage/ -v
```

| File | Covers |
|---|---|
| `contract_test.go` | The `FileReader` and `FileStore` contracts for every store, plus the archive copying its input |
| `invoice_test.go` | `InvoiceService` (publish, correct, preview, withdraw twice, missing invoice) and `InvoiceDownloads` from the archive |

---

## Before vs after at a glance

| Question | Before | After |
|---|---|---|
| Can I swap `DiskStore` for another store? | Only for `DiskStore` itself; the others break `InvoiceService` in different ways | Yes, all three writable stores behave the same |
| Do tests with `MemoryStore` match production? | No, `Preview` behaves differently | Yes, the same contract test passes for both |
| What stops the archive being used to publish? | Nothing; it panics at runtime | The compiler |
| Where are the rules written down? | A comment nobody checks | A comment **and** a test every store must pass |

## Common misunderstandings

- **"It compiles, so it implements the interface."** It satisfies the method signatures. Whether it can be substituted depends on its behavior, which the compiler can't check.
- **"Return an error instead of panicking and it's fine."** Not if the contract says the operation works. A store whose `Save` always fails is still not a usable `FileStore`. If a type can't do what the interface promises, give it a smaller interface.
- **"LSP is about inheritance."** It's usually taught with subclasses, but in Go it applies to every interface implementation, including fakes in tests.
