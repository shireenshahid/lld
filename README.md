# LLD: SOLID principles in Go

Practice exercises for the SOLID principles, written in Go. Each principle gets its own folder with a "before" version (everything in one place) and a refactored version.

| Folder | Principle | Status |
|--------|-----------|--------|
| `srp/` | Single Responsibility | Done |

## Prerequisites

1. **Go 1.27 or newer.** Check with `go version`. Download it from <https://go.dev/dl/>.
2. **A C compiler.** The SQLite driver ([mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)) uses cgo, so Go needs a C compiler to build it.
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

## Running the tests

```bash
go test ./...
```

## Project structure

```
lld/
├── go.mod
├── README.md
└── srp/                      Single Responsibility Principle
    ├── all_in_one.go         "before": one function does everything
    ├── cmd/shop/main.go      wires everything together and runs it
    └── order/
        ├── service.go        OrderService: coordinates the steps
        ├── validator.go      checks the items
        ├── pricing.go        calculates the total with VAT
        ├── order_repo.go     saves orders to SQLite and creates the table
        └── notifier.go       sends the confirmation email
```

## Troubleshooting

- **`Binary was compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo to work`**: install a C compiler (see Prerequisites), then run `go env -w CGO_ENABLED=1`.
- **`exec: "gcc": executable file not found`**: no C compiler on your `PATH`. See Prerequisites.
- **`go: go.mod requires go >= 1.27.1`**: update Go, or let Go download the right version automatically (the default `GOTOOLCHAIN=auto` does this).
