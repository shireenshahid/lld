# Single Responsibility Principle (SRP)

> A module should have one, and only one, reason to change.

"Reason to change" means **who** asks for the change. If finance, the database team and marketing can all force you to edit the same piece of code, that code has too many responsibilities. Each of those people should be able to get their change without touching the others' code.

This folder shows the same feature, placing an order in an online shop, written twice:

| | File(s) | Design |
|---|---|---|
| **Before** | `all_in_one.go` | One method does everything |
| **After** | `order/` + `cmd/shop/main.go` | One type per responsibility, plus a coordinator |

Run the "after" version from the repo root with `go run ./srp/cmd/shop`. See the [root README](../README.md) for setup.

---

## Before: `all_in_one.go`

`OrderService.PlaceOrder` does four separate jobs in one method:

```go
func (s *OrderService) PlaceOrder(customerEmail string, items []Item) (int64, error) {
	// 1. Validate         -> business rules
	// 2. Calculate total  -> pricing / VAT
	// 3. Save to database -> sql.Open("sqlite3", "shop.db") + INSERT
	// 4. Send email       -> smtp.SendMail("smtp.shop.com:587", ...)
}
```

### Reasons this one method can change

| Change request | Who asks | Part of the method it touches |
|---|---|---|
| "Quantity limit of 10 per item" | Product | Validation |
| "VAT goes from 21% to 9% for books" | Finance | Pricing |
| "Move from SQLite to Postgres" | Database / platform team | Persistence |
| "Use SendGrid instead of SMTP" / "Change the email text" | Marketing / ops | Notification |

Four teams, one method. Every change risks breaking the other three parts, and every change shows up in the same file's history.

### Why it hurts

- **You can't test the pieces separately.** To check the VAT calculation you must call `PlaceOrder`, which opens a real database file and connects to a real mail server.
- **Everything is hard-coded.** The database path, SMTP host, sender address and VAT rate are all fixed inside the method. Changing them means editing the method itself.
- **The method opens and closes the database on every call**, because nobody else owns the connection.
- **You can't reuse anything.** Another feature that needs the VAT calculation (a cart preview, say) has to copy it.

---

## After: `order/` package

Each responsibility moved into its own type, and each file has a single reason to change:

| File | Type | Responsibility | Changes when… |
|---|---|---|---|
| `validator.go` | `Validate(items)` | Is this order allowed? | Business rules change |
| `pricing.go` | `PriceCalculator` | What does it cost? | VAT or pricing rules change |
| `order_repo.go` | `OrderRepository` (interface) + `SQLiteOrderRepository` | Store the order, create the table | The database or schema changes |
| `notifier.go` | `Notifier` (interface) + `SMTPNotifier` | Tell the customer | The email provider or message changes |
| `service.go` | `OrderService` | Run the steps in the right order | The **order-placing workflow** changes |
| `cmd/shop/main.go` | `main` | Build the real objects and wire them together | Configuration changes (DB path, SMTP host, VAT rate) |

### How the pieces fit

```
                     cmd/shop/main.go
          (opens the DB, picks SMTP, sets the VAT rate)
                            │ builds & injects
                            ▼
                    ┌───────────────┐
                    │ OrderService  │  only coordinates
                    │  PlaceOrder() │
                    └───────┬───────┘
        ┌──────────────┬────┴─────────┬──────────────────┐
        ▼              ▼              ▼                  ▼
   Validate()   PriceCalculator  OrderRepository      Notifier
                                 (interface)          (interface)
                                      │                  │
                           SQLiteOrderRepository    SMTPNotifier
```

### The coordinator

`PlaceOrder` reads like a description of the business process. It contains no SQL, no SMTP and no VAT maths:

```go
func (s *OrderService) PlaceOrder(email string, items []Item) (int64, error) {
	if err := Validate(items); err != nil {
		return 0, err
	}
	total := s.pricing.Total(items)
	id, err := s.repo.Save(email, total)
	if err != nil {
		return 0, err
	}
	if err := s.notifier.OrderConfirmed(email, id, total); err != nil {
		return id, fmt.Errorf("order saved but email failed: %w", err)
	}
	return id, nil
}
```

`OrderService` gets its collaborators through `NewOrderService(pricing, repo, notifier)` instead of creating them itself.

### Design decisions worth noticing

- **The repository and notifier are interfaces.** `OrderService` depends on the `OrderRepository` and `Notifier` interfaces, not on SQLite or SMTP. That's what makes it testable with fakes, and it's a preview of the Dependency Inversion Principle.
- **`main` owns the database connection.** It opens `*sql.DB` once, checks it with `Ping`, passes it to `NewSQLiteOrderRepository`, and closes it on exit. The repository only uses the connection it's given.
- **The schema lives in the repository.** `Migrate()` creates the `orders` table with `CREATE TABLE IF NOT EXISTS`. It sits next to the `INSERT` because both change for the same reason: the database changes.
- **SRP applies inside the notifier too.** `confirmationMessage()` builds the email text, and `OrderConfirmed()` delivers it. The wording can change without touching SMTP code.
- **The SQLite driver is imported in `main` only.** The `order` package never mentions `go-sqlite3`, so switching databases doesn't touch the business code.

---

## Before vs after at a glance

| Question | Before | After |
|---|---|---|
| Where do I change the VAT rate? | Inside `PlaceOrder`, next to SQL and SMTP code | `pricing.go`, or just the value passed in `main.go` |
| Can I test pricing without a DB or mail server? | No | Yes: `NewPriceCalculator(0.21).Total(items)` |
| Can I test `PlaceOrder` without a DB or mail server? | No | Yes: pass fake `OrderRepository` and `Notifier` implementations |
| Switching SQLite → Postgres touches… | `PlaceOrder` | A new repository type + one line in `main.go` |
| Switching SMTP → SendGrid touches… | `PlaceOrder` | A new notifier type + one line in `main.go` |
| How many DB connections per order? | A new one every call | One shared connection for the whole program |

## Example: testing with fakes

Because `OrderService` only knows about interfaces, a test can replace the database and mail server with simple in-memory fakes:

```go
type fakeRepo struct{ saved float64 }

func (f *fakeRepo) Save(email string, total float64) (int64, error) {
	f.saved = total
	return 1, nil
}

type fakeNotifier struct{ called bool }

func (f *fakeNotifier) OrderConfirmed(email string, id int64, total float64) error {
	f.called = true
	return nil
}

func TestPlaceOrder(t *testing.T) {
	repo, notifier := &fakeRepo{}, &fakeNotifier{}
	svc := NewOrderService(NewPriceCalculator(0.21), repo, notifier)

	if _, err := svc.PlaceOrder("a@b.com", []Item{{"A", 10, 1}}); err != nil {
		t.Fatal(err)
	}
	if !notifier.called {
		t.Error("expected a confirmation to be sent")
	}
}
```

This is impossible with `all_in_one.go`.

## Common misunderstanding

**Splitting code into more files is not SRP.** If every function is still a method on the same struct, it's still one type with many reasons to change. SRP is about separating code by *who* asks for changes, and in Go that usually means separate types, often behind small interfaces.
