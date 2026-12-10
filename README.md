# LLD: SOLID principles in Go

Practice exercises for the SOLID principles, written in Go. Each principle gets its own folder with a "before" version (everything in one place) and a refactored version.

| Folder | Principle | Example | Status |
|--------|-----------|---------|--------|
| [`srp/`](srp/README.md) | Single Responsibility | Placing an order: validate, price, save, email | Done |
| [`ocp/`](ocp/README.md) | Open/Closed | Checkout with pluggable payment methods | Done |
| [`lsp/`](lsp/README.md) | Liskov Substitution | Invoice storage with swappable backends | Done |
| [`isp/`](isp/README.md) | Interface Segregation | Order store used by checkout, webhooks, reminders and reports | Done |
| [`dip/`](dip/README.md) | Dependency Inversion | Order service with a pluggable database and mailer | Done |

Each folder has its own README that explains the code before and after the refactor.

> **LSP says don't promise what you can't do. ISP says don't ask for what you won't use.**

## Prerequisites

1. **Go 1.27 or newer.** Check with `go version`. Download it from <https://go.dev/dl/>.
2. **A C compiler (SRP example only).** The SQLite driver ([mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)) uses cgo, so Go needs a C compiler to build it.
   - **macOS:** `xcode-select --install`
   - **Ubuntu/Debian:** `sudo apt install build-essential`
   - **Fedora:** `sudo dnf install gcc`
   - **Windows:** install GCC through [MSYS2](https://www.msys2.org/) (`pacman -S mingw-w64-ucrt-x86_64-gcc`) and add its `bin` folder to your `PATH`.
3. **Optional:** the `sqlite3` command-line tool, to look inside the database.

Make sure cgo is on (it is by default when a C compiler is found):

```bash
go env CGO_ENABLED   # should print 1
```

## Getting started

```bash
git clone <your-repo-url> lld
cd lld
go mod download
```

## Running the SRP example

Run from the repository root:

```bash
go run ./srp/cmd/shop
```

The first build compiles SQLite from C, so it can take a minute. Later runs are fast.

On start, the program:

1. Opens (or creates) `shop.db` in the folder you ran it from.
2. Creates the `orders` table if it doesn't exist yet.
3. Places a sample order, saves it, and tries to send a confirmation email.

### About the email

The example points at `smtp.shop.com`, which isn't a real mail server, so you'll see:

```
Error placing order: order saved but email failed: ...
```

That's expected: the order **is** saved, only the email fails. To send real mail, change `Host`, `From` and `Auth` on the `SMTPNotifier` in `srp/cmd/shop/main.go`. For local testing, a tool like [Mailpit](https://mailpit.axllent.org/) gives you a fake SMTP server on `localhost:1025`.

### Looking at the database

```bash
sqlite3 shop.db "SELECT * FROM orders;"
```

To start fresh, delete `shop.db`; it is recreated on the next run.

## Running the OCP example

```bash
go run ./ocp/cmd/checkout
```

This needs no database, mail server or C compiler. It runs a list of sample payments and refunds through all four payment methods (iDEAL, card, PayPal, Klarna), including some that are meant to fail:

```
iDEAL: redirecting to bank for order #1001, €50.24
Card: charging €122.41 for order #1002
...
order #1004: payment failed: failed to process payment via card: card payments over €5000 need 3-D Secure
order #1006: payment failed: invalid payment amount for klarna: klarna orders must be at least €35.00, got €20.00
order #1007: payment failed: unsupported payment method: bitcoin
...
order #1001: refund failed: ideal does not support refunds
```

The payments are simulated: they print what would happen instead of calling a real provider.

## Running the LSP example

```bash
go run ./lsp/cmd/invoices
```

It runs the same invoice scenario (publish, correct, preview, withdraw twice) against the disk, memory and cloud stores, then downloads from the read-only archive. All three stores print the same thing:

```
== disk
preview: "DRAFTCE #42 EUR 48.40"
get:     "INVOICE #42 EUR 48.40"
after withdraw: no invoice for this order
== memory
...
== archive
get 7: "INVOICE #7 EUR 12.10" <nil>
get 8: "" no invoice for this order
```

The disk store writes to a temporary folder that is removed afterwards. The cloud store is simulated in memory.

## Running the ISP example

```bash
go run ./isp/cmd/shop
```

One in-memory order store is passed to four parts of the shop (checkout, payment webhook, nightly reminders, revenue report), each of which only sees the methods it asks for:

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
...
```

A second demo plugs in a read-only replica for reports and reminders, while writes still go to the main store:

```bash
go run ./isp/cmd/replica
```

## Running the DIP example

```bash
go run ./dip/cmd/shop
```

`main` creates an in-memory database and a mailer that prints to the console, and passes both into the order service:

```
to: alice@example.com
subject: Order confirmed

Thanks for your order #1 (€48.40).

orders in db:
  #1 alice@example.com €48.40
```

## Running the tests

```bash
go test ./...              # everything
go test ./srp/order/ -v    # one example, with test names
go test ./ocp/payment/ -v
go test ./lsp/storage/ -v
go test ./isp/shop/ -v
go test ./dip/order/ -v
```

The SRP repository tests use an in-memory SQLite database, so they also need the C compiler. The other tests need nothing extra.

## Project structure

```
lld/
├── go.mod
├── README.md
├── srp/                      Single Responsibility Principle
│   ├── README.md             before vs after explained
│   ├── all_in_one.go         "before": one function does everything
│   ├── cmd/shop/main.go      wires everything together and runs it
│   └── order/
│       ├── service.go        OrderService: coordinates the steps
│       ├── validator.go      checks the items
│       ├── pricing.go        calculates the total with VAT
│       ├── order_repo.go     saves orders to SQLite and creates the table
│       ├── notifier.go       sends the confirmation email
│       └── *_test.go         one test file per part
├── ocp/                      Open/Closed Principle
│   ├── README.md             before vs after explained
│   ├── all_in_one.go         "before": a switch on the method name in every function
│   ├── cmd/checkout/main.go  registers the payment methods and runs sample payments
│   └── payment/
│       ├── payment.go        the Provider, Refunder and Validator interfaces
│       ├── processor.go      Processor: looks up a method and runs it, no switch
│       ├── ideal.go          flat fee, no refunds
│       ├── card.go           percentage fee, €5000 limit
│       ├── paypal.go         percentage fee
│       ├── klarna.go         added later without touching processor.go
│       └── *_test.go         tests per method, plus processor tests with fakes
├── lsp/                      Liskov Substitution Principle
│   ├── README.md             before vs after explained
│   ├── all_in_one.go         "before": stores that compile but break the contract
│   ├── cmd/invoices/main.go  runs the same scenario against every store
│   └── storage/
│       ├── storage.go        the FileReader and FileStore interfaces and their contract
│       ├── disk.go           files in a directory
│       ├── memory.go         in-memory, used in tests
│       ├── cloud.go          simulated S3-style bucket
│       ├── archive.go        read-only, implements FileReader only
│       ├── invoice.go        InvoiceService (needs FileStore) and InvoiceDownloads (needs FileReader)
│       └── *_test.go         one contract test run against every store
├── isp/                      Interface Segregation Principle
│   ├── README.md             before vs after explained
│   ├── all_in_one.go         "before": one 8-method OrderStore that everything depends on
│   ├── all_in_one_test.go    the 8-method fake that a 1-method job needs
│   ├── cmd/shop/main.go      one store passed to all four parts of the shop
│   ├── cmd/replica/main.go   reports and reminders read from a read-only replica
│   └── shop/
│       ├── order.go          the Order type
│       ├── checkout.go       Checkout, asks for OrderCreator
│       ├── payment_webhook.go  PaymentWebhook, asks for PaidMarker
│       ├── reminder.go       ReminderJob, asks for UnpaidLister
│       ├── revenue_report.go RevenueReport, asks for RevenueSource
│       ├── memory_store.go   implements all of them
│       ├── replica_store.go  read-only: only Get, ListUnpaid and RevenueByMonth
│       └── *_test.go         one test file per source file, each with a tiny fake
└── dip/                      Dependency Inversion Principle
    ├── README.md             before vs after explained
    ├── all_in_one.go         "before": OrderService creates its own Postgres repo and SMTP mailer
    ├── cmd/shop/main.go      the only place that knows every package; wires them together
    ├── order/service.go      the business logic and the Repository and Mailer interfaces it needs
    ├── memdb/store.go        in-memory Repository
    └── email/console.go      Mailer that prints instead of sending
```

## Troubleshooting

- **`Binary was compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo to work`**: install a C compiler (see Prerequisites), then run `go env -w CGO_ENABLED=1`.
- **`exec: "gcc": executable file not found`**: no C compiler on your `PATH`. See Prerequisites.
- **`go: go.mod requires go >= 1.27.1`**: update Go, or let Go download the right version automatically (the default `GOTOOLCHAIN=auto` does this).
