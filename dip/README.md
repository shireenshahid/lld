# Dependency Inversion Principle (DIP)

> High-level code should not depend on low-level details. Both should depend on abstractions.

"High-level" is the business logic: placing an order. "Low-level" is the plumbing: which database, which mail server. DIP says the business logic shouldn't know or care which plumbing it runs on. It describes what it needs with interfaces, and something else (usually `main`) plugs in the real implementations.

You've already been doing this in every exercise: `main` creates the store or the provider and passes it into a type that only knows an interface. This folder shows it on its own, as small as possible.

| | File(s) | Design |
|---|---|---|
| **Before** | `all_in_one.go` | `OrderService` creates its own Postgres repo and SMTP mailer |
| **After** | `order/`, `memdb/`, `email/`, `cmd/shop/` | `order` defines the interfaces it needs; `main` decides what to plug in |

Run the "after" version from the repo root with `go run ./dip/cmd/shop`.

---

## Before

```go
type OrderService struct {
	repo   *PostgresRepo
	mailer *SMTPMailer
}

func NewOrderService() *OrderService {
	return &OrderService{
		repo:   &PostgresRepo{dsn: "postgres://prod-db:5432/shop"},
		mailer: &SMTPMailer{host: "smtp.shop.com:587"},
	}
}
```

The business logic depends directly on two concrete types and creates them itself:

- **You can't test it** without the production database and mail server. There's no way to pass in anything else.
- **You can't run it locally** with an in-memory database or print emails to the console instead of sending them.
- **Switching providers means editing the business logic.** Moving from SMTP to SendGrid changes `OrderService`, even though placing an order works exactly the same.
- **The connection details are hard-coded** in the business code.

```
OrderService ──► PostgresRepo
             └─► SMTPMailer
```

## After

The `order` package says what it needs, in its own terms:

```go
// order/service.go
type Repository interface {
	Save(email string, total float64) (int64, error)
}

type Mailer interface {
	Send(to, subject, body string) error
}

func NewService(repo Repository, mailer Mailer) *Service
```

The implementations live in their own packages and don't know `order` exists:

| Package | Type | What it is |
|---|---|---|
| `memdb` | `Store` | In-memory database |
| `email` | `Console` | Prints emails instead of sending them |

`main` is the only place that knows about everything, and it wires it together:

```go
db := &memdb.Store{}
svc := order.NewService(db, email.Console{W: os.Stdout})
```

### The "inversion"

Before, the arrows pointed from the business logic down to the details. Now both sides point at the interfaces, which belong to the business logic:

```
           main  (wires everything)
          /  |  \
         ▼   ▼   ▼
  memdb.Store   order.Service   email.Console
        \      (Repository,      /
         \       Mailer)        /
          └──── satisfy ───────┘
```

You can see it in the imports (`go list -f '{{.Imports}}'`):

```
order        -> errors fmt
memdb        -> sync
email        -> fmt io
cmd/shop     -> lld/dip/email lld/dip/memdb lld/dip/order ...
```

`order` imports neither `memdb` nor `email`, and they don't import `order`. Go's implicit interfaces make this possible: `memdb.Store` satisfies `order.Repository` just by having a matching `Save` method.

To add a real Postgres repository or a SendGrid mailer, you write a new package with the right method and change one line in `main`. `order` doesn't change.

## Tests

```bash
go test ./dip/order/ -v
```

`service_test.go` tests `PlaceOrder` with small fakes: success, invalid total, save failing (no email sent), and email failing (order ID still returned). No database or mail server is needed. With the "before" code, these tests couldn't be written.

## How this relates to the other principles

- **SRP** split `OrderService` into parts. **DIP** is why those parts are passed in rather than created inside.
- **OCP**: because `order` depends on an interface, a new mailer is an extension, not a modification.
- **ISP**: the interfaces are small and owned by the code that uses them, so implementations only need what `order` actually calls.

## Common misunderstandings

- **DIP is not a DI framework.** In Go you rarely need one. Passing dependencies to a constructor (`NewService(repo, mailer)`) and wiring them in `main` is enough.
- **Not every dependency needs an interface.** `fmt`, `errors` and your own simple value types are fine to use directly. Use an interface for things you want to swap: databases, external services, clocks, anything slow or flaky in tests.
- **The interface belongs to the user, not the implementation.** `Repository` lives in `order`, not in `memdb`. That's what makes the dependency point the "inverted" way.
