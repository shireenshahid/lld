# Interface Segregation Principle (ISP)

> No code should be forced to depend on methods it doesn't use.

**LSP says don't promise what you can't do. ISP says don't ask for what you won't use.**

LSP looks at an interface from the implementer's side: can this type keep every promise? ISP looks at it from the caller's side: does this code need everything it asks for? Even when one type can do everything (here, a store that implements all eight order methods), each piece of code that uses it should ask only for the methods it calls.

Go makes this easy. A type satisfies any interface whose methods it has, without declaring it, so the **code that uses** a dependency can define the small interface it needs, right next to itself.

| | File(s) | Design |
|---|---|---|
| **Before** | `all_in_one.go`, `all_in_one_test.go` | One 8-method `OrderStore` interface, and every part of the shop depends on all of it |
| **After** | `shop/` + `cmd/shop/main.go` | Each type declares a small interface with only the methods it calls; one store satisfies them all |

Run the "after" version from the repo root with `go run ./isp/cmd/shop`. See the [root README](../README.md) for setup.

---

## Before: `all_in_one.go`

```go
type OrderStore interface {
	Create(o Order) (int64, error)
	Get(id int64) (Order, error)
	MarkPaid(id int64) error
	Cancel(id int64) error
	ListUnpaid(olderThan time.Duration) ([]Order, error)
	RevenueByMonth(year int) (map[time.Month]float64, error)
	ExportCSV(w io.Writer) error
	DeleteAll() error // only used to clean up between tests
}

type Checkout       struct{ orders OrderStore }
type PaymentWebhook struct{ orders OrderStore }
type ReminderJob    struct{ orders OrderStore; send func(email, message string) error }
type RevenueReport  struct{ orders OrderStore }
```

Each type asks for all eight methods. This is what they actually call:

| Type | Calls | Out of 8 |
|---|---|---|
| `Checkout` | `Create` | 1 |
| `PaymentWebhook` | `Get`, `MarkPaid` | 2 |
| `ReminderJob` | `ListUnpaid` | 1 |
| `RevenueReport` | `RevenueByMonth` | 1 |

`Cancel`, `ExportCSV` and `DeleteAll` aren't used by any of them.

### Why it hurts

**Every test fake has to implement everything.** `ReminderJob` calls one method, but its fake in `all_in_one_test.go` needs eight:

```go
func (f *fakeOrders) ListUnpaid(time.Duration) ([]Order, error) { return f.unpaid, nil }

// Everything below exists only to satisfy OrderStore.
func (f *fakeOrders) Create(Order) (int64, error)                        { panic("not used") }
func (f *fakeOrders) Get(int64) (Order, error)                           { panic("not used") }
func (f *fakeOrders) MarkPaid(int64) error                               { panic("not used") }
func (f *fakeOrders) Cancel(int64) error                                 { panic("not used") }
func (f *fakeOrders) RevenueByMonth(int) (map[time.Month]float64, error) { panic("not used") }
func (f *fakeOrders) ExportCSV(io.Writer) error                          { panic("not used") }
func (f *fakeOrders) DeleteAll() error                                   { panic("not used") }
```

Seven lines of noise, repeated in the fake for every other type.

**Unrelated changes ripple everywhere.** Add a ninth method to `OrderStore` and every fake in the codebase stops compiling, including fakes for code that will never call the new method.

**The signature hides what the code really does.** `NewReminderJob(orders OrderStore, ...)` says the reminder job *could* create, cancel or delete orders. You have to read the body to learn it only lists unpaid ones. A reviewer can't tell from the signature that it's safe.

**Narrower implementations can't be used.** Finance wants reports to run against a read-only database replica. A replica can't `Create` or `MarkPaid`, so it can't be an `OrderStore` without fake methods. That's the `ArchiveStore` problem from the LSP exercise again.

**Test helpers leak into production.** `DeleteAll` is on the interface "only for tests", so every production store has to implement it, and any code holding an `OrderStore` could call it.

---

## After: `shop/`

Each type declares exactly what it needs, in its own file:

```go
// checkout.go
type OrderCreator interface {
	Create(o Order) (int64, error)
}

// payment_webhook.go
type PaidMarker interface {
	Get(id int64) (Order, error)
	MarkPaid(id int64) error
}

// reminder.go
type UnpaidLister interface {
	ListUnpaid(olderThan time.Duration) ([]Order, error)
}

// revenue_report.go
type RevenueSource interface {
	RevenueByMonth(year int) (map[time.Month]float64, error)
}
```

A small interface doesn't have to mean one method. `PaidMarker` has two, because `PaymentWebhook` checks whether the order is already paid before marking it (payment providers retry webhooks).

| File | Type | Asks for |
|---|---|---|
| `order.go` | `Order`, `ErrOrderNotFound` | – |
| `checkout.go` | `Checkout` | `OrderCreator` |
| `payment_webhook.go` | `PaymentWebhook` | `PaidMarker` |
| `reminder.go` | `ReminderJob` | `UnpaidLister` |
| `revenue_report.go` | `RevenueReport` | `RevenueSource` |
| `memory_store.go` | `MemoryStore` | – (implements all of them) |

### One store, four views

`MemoryStore` still has every method, including `Cancel` and `ExportCSV`. It doesn't declare any of the four interfaces; it satisfies them automatically:

```go
store := shop.NewMemoryStore()

checkout  := shop.NewCheckout(store)                // sees Create
webhook   := shop.NewPaymentWebhook(store)          // sees Get, MarkPaid
reminders := shop.NewReminderJob(store, printMail)  // sees ListUnpaid
report    := shop.NewRevenueReport(store)           // sees RevenueByMonth
```

`memory_store.go` checks this at compile time:

```go
var (
	_ OrderCreator  = (*MemoryStore)(nil)
	_ PaidMarker    = (*MemoryStore)(nil)
	_ UnpaidLister  = (*MemoryStore)(nil)
	_ RevenueSource = (*MemoryStore)(nil)
)
```

### Design decisions

- **The big `OrderStore` interface is gone.** Nothing needs it anymore, and keeping it would invite someone to write `func NewX(s OrderStore)` again.
- **`DeleteAll` is gone.** Each test creates a fresh store with `NewMemoryStore()`, so nothing needed it. Test-only cleanup doesn't belong on an interface.
- **The interfaces are exported.** `NewCheckout` is a public function, so its parameter type should be public too. Otherwise it doesn't show up in `go doc` and callers can't see what they need to pass.
- **Interfaces are named after what the dependency does,** not after the code that uses it: `UnpaidLister`, not `ReminderStore`.
- **The store sets `CreatedAt`,** like a database default. `Checkout` doesn't need a clock, and tests control time in one place (`MemoryStore.now`).

---

## Tests

Each fake now has only the methods its type uses. The `ReminderJob` fake from before:

```go
type fakeUnpaidLister struct {
	unpaid    []Order
	err       error
	olderThan time.Duration
}

func (f *fakeUnpaidLister) ListUnpaid(olderThan time.Duration) ([]Order, error) {
	f.olderThan = olderThan
	return f.unpaid, f.err
}
```

No `panic("not used")`, and adding a method to `MemoryStore` doesn't touch it.

```bash
go test ./isp/shop/ -v
```

| File | Covers |
|---|---|
| `checkout_test.go` | Order created, zero or negative totals rejected, store errors returned |
| `payment_webhook_test.go` | Unpaid order marked paid, retries for paid orders ignored, `Get` and `MarkPaid` errors |
| `reminder_test.go` | One reminder per unpaid order, the `RemindAfter` window, stops at the first failed send, list errors |
| `revenue_report_test.go` | All twelve months printed, including empty ones; nothing printed on error |
| `memory_store_test.go` | The store itself: create, get, mark paid, cancel, not-found errors, unpaid list, revenue by month, CSV export |

## The demo

```bash
go run ./isp/cmd/shop
```

```
== Checkout
placed orders #3 and #4
rejected order: total must be positive

== Payment webhook
order #3 marked paid (retry ignored)
webhook for unknown order: order #999: order not found

== Nightly reminders
to forgetful@example.com: Order #2 (€35.50) is still waiting for payment.
1 reminder(s) sent

== Revenue 2026
January   €      0.00
...
December  €    169.95

== CSV export
id,email,total,paid,created_at
1,old-paid@example.com,120.00,true,...
```

---

## The read-only replica

With the small interfaces, a `ReplicaOrderStore` that has only `Get`, `ListUnpaid` and `RevenueByMonth` works with `ReminderJob` and `RevenueReport` straight away. The compiler rejects it for `Checkout` and `PaymentWebhook`, which need `Create` and `MarkPaid`. With the old design it couldn't be used anywhere without fake write methods.

## Before vs after at a glance

| Question | Before | After |
|---|---|---|
| Methods the `ReminderJob` test fake must implement | 8 | 1 |
| Adding a method to the store breaks… | Every fake for every type | Nothing |
| Can you tell what `ReminderJob` does from its constructor? | No, it takes the whole store | Yes, it only lists unpaid orders |
| Can a read-only replica be used for reports? | No | Yes |
| Where do test-only methods live? | On the production interface | Nowhere; tests make a fresh store |

## Common misunderstandings

- **"Small interface" doesn't mean one method.** It means exactly the methods the code calls. `PaidMarker` has two.
- **The store doesn't get smaller.** `MemoryStore` still does everything. ISP is about what callers *ask for*, not about splitting the implementation.
- **Don't define the interface next to the implementation "for everyone".** In Go, the interface usually belongs with the code that uses it. That's why `UnpaidLister` lives in `reminder.go`, not in `memory_store.go`.
- **ISP and LSP often meet.** In the OCP exercise iDEAL didn't implement `Refunder`, and in the LSP exercise the archive didn't implement `FileStore`. Those splits fixed implementations that couldn't keep a promise (LSP). This exercise splits for callers that don't need everything (ISP). The technique is the same: smaller interfaces.
