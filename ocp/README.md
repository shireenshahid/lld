# Open/Closed Principle (OCP)

> Software should be **open for extension** but **closed for modification**.

You should be able to add new behavior by **writing new code**, not by editing code that already works and is already tested.

Go has no classes or inheritance, so in Go "extension" means **a new type that implements an existing interface**. The classic warning sign is a `switch` (or an `if/else` chain) on a kind or a name, especially when the same `switch` appears in several functions.

This folder shows a checkout that supports several payment methods, written twice:

| | File(s) | Design |
|---|---|---|
| **Before** | `all_in_one.go` | One `Checkout` type with a `switch method` in every function |
| **After** | `payment/` + `cmd/checkout/main.go` | One type per payment method behind interfaces, and a `Processor` that never changes |

Run the "after" version from the repo root with `go run ./ocp/cmd/checkout`. See the [root README](../README.md) for setup.

---

## Before: `all_in_one.go`

`Checkout` supports iDEAL, card and PayPal. Every function needs to know about every payment method:

```go
func (c *Checkout) Fee(method string, amount float64) (float64, error) {
	switch method {
	case "ideal":  ...
	case "card":   ...
	case "paypal": ...
	default:       return 0, fmt.Errorf("unsupported payment method %q", method)
	}
}

func (c *Checkout) Pay(method string, ...)    { switch method { ... } }
func (c *Checkout) Refund(method string, ...) { switch method { ... } }
```

### The test: add Klarna

The business asks for Klarna ("pay later"): a 2.5% fee with a €0.50 minimum, no orders under €35, and card-style refunds. In the "before" code that means:

| Edit | Where |
|---|---|
| Add a `case "klarna"` with the fee rule | `Fee` |
| Add a `case "klarna"` with the €35 check and the payment | `Pay` |
| Add a `case "klarna"` with the refund | `Refund` |

That's three edits inside functions that already handle real money for iDEAL, card and PayPal customers.

### Why it hurts

- **Every new method risks breaking the existing ones.** One typo in a shared `switch` can break card payments while you're adding Klarna.
- **It's easy to forget a place.** Add Klarna to `Fee` and `Pay` but forget `Refund`, and the code compiles fine. You only find out when a customer asks for their money back.
- **Everything has to be retested.** Because the edited functions handle every method, a change for Klarna means iDEAL, card and PayPal all need retesting too.
- **One method's rules are scattered.** Klarna's fee, its minimum and its refund behavior live in three different functions, mixed in with everyone else's.

---

## After: `payment/` package

### The interfaces (`payment.go`)

```go
// Every payment method implements this.
type Provider interface {
	Fee(amount float64) (float64, error)
	Pay(orderID int64, amount float64) error
}

// Optional: only methods that support refunds implement this.
type Refunder interface {
	Refund(orderID int64, amount float64) error
}

// Optional: only methods with rules about the order amount implement this.
type Validator interface {
	Validate(amount float64) error
}
```

### The processor (`processor.go`)

`Processor` keeps a `map[string]Provider` and looks up the method by name. There's no `switch` anywhere:

```go
p := payment.NewProcessor()
p.Register("ideal",  &payment.Ideal{})
p.Register("card",   &payment.Card{})
p.Register("paypal", &payment.PayPal{})
p.Register("klarna", &payment.Klarna{})

p.Pay("card", 1002, 120.00)
p.Refund("card", 1002, 120.00)
```

`Pay` runs the same steps for every method:

1. **Look up** the provider. An unknown name gives `unsupported payment method`.
2. **Validate**, but only if the provider implements `Validator`.
3. **Calculate the fee** with `Fee`.
4. **Charge** the amount plus the fee with `Pay`.

`Refund` looks up the provider and checks whether it implements `Refunder`. If it doesn't, the refund is rejected with `<method> does not support refunds`.

### One file per payment method

| File | Fee | Extra rules | Refunds |
|---|---|---|---|
| `ideal.go` | flat €0.29 | – | No: doesn't implement `Refunder` |
| `card.go` | 1.8% + €0.25 | Total over €5000 rejected (3-D Secure) | Yes |
| `paypal.go` | 2.9% + €0.35 | – | Yes |
| `klarna.go` | 2.5%, at least €0.50 | Orders under €35 rejected, via `Validate` | Yes |

Each method's rules live together in its own file, and nowhere else.

### Adding Klarna, the proof

Klarna was added **after** the processor was written. It took:

1. **A new file, `klarna.go`,** with a `Klarna` type implementing `Provider`, `Refunder` and `Validator`.
2. **A new file, `klarna_test.go`.**
3. **One line in `main.go`:** `p.Register("klarna", &payment.Klarna{})`.

`processor.go`, `ideal.go`, `card.go` and `paypal.go` were not touched, so they can't have been broken, and their tests still pass unchanged. That's what "closed for modification" means.

---

## Go techniques used

### Optional interfaces with a type assertion

Not every payment method can do everything. Instead of forcing every type to implement every method, the processor **asks at runtime**:

```go
rp, ok := pm.(Refunder)
if !ok {
	return fmt.Errorf("%s does not support refunds", methodName)
}
return rp.Refund(orderID, amount)
```

The `Validator` check works the same way. This is a common Go pattern; the standard library does the same, for example `io.Copy` checks whether a reader also implements `io.WriterTo`.

Note what iDEAL **doesn't** have: a `Refund` method that always returns "not supported". That would be a type pretending to support something it can't, which breaks the next principle, Liskov Substitution.

### Compile-time interface checks

Each file starts with lines like:

```go
var (
	_ Provider  = (*Klarna)(nil)
	_ Refunder  = (*Klarna)(nil)
	_ Validator = (*Klarna)(nil)
)
```

Go has no `implements` keyword, so a typo in a method signature would otherwise only show up where the type is used. These lines make `go build` fail right in the type's own file. They cost nothing at runtime.

### Validation separate from the fee

Klarna's €35 minimum lives in `Validate`, not in `Fee`. That keeps `Fee` a pure calculation (SRP again), so a cart page could show the Klarna fee for any basket without getting an error.

---

## Before vs after at a glance

| Question | Before | After |
|---|---|---|
| Adding a payment method means… | Editing `Fee`, `Pay` and `Refund` | A new file + one `Register` line |
| Can adding Klarna break card payments? | Yes, it edits the same functions | No, `card.go` isn't touched |
| Where are Klarna's rules? | Spread across three `switch` statements | All in `klarna.go` |
| Forgetting to handle refunds for a new method… | Compiles, fails in production | Handled: no `Refunder` gives a clear error |
| A method that can't refund… | Needs a `case` that returns an error | Simply doesn't implement `Refunder` |
| Testing the processor | Needs every real payment method | Uses fake providers (`processor_test.go`) |

## Tests

```bash
go test ./ocp/payment/ -v
```

| File | Covers |
|---|---|
| `providers_test.go` | Fees for iDEAL, card and PayPal; the card limit; real providers through the processor |
| `klarna_test.go` | Klarna's €35 minimum (`Validate`), its fee and minimum fee, and the full flow through the processor |
| `processor_test.go` | The processor with **fake** providers: unknown methods, amount + fee charged, validation and fee errors stopping the payment, refund support detected, errors wrapped with the method name |
| `payment_test.go` | Rounding to cents |

## Common misunderstandings

- **"Closed for modification" doesn't mean the code never changes.** `main.go` still gets a new `Register` line for each method. The goal is to keep changes away from the code that already works, the processor and the existing methods, and to collect them in one obvious place.
- **Moving the `switch` isn't OCP.** A `NewProvider(name string)` function with a `switch` inside it is better than three switches, but you still edit it for every new method. A registry (the map) avoids that.
- **Not every `switch` is a violation.** A `switch` over a fixed set that never grows (the days of the week) is fine. OCP matters where you **expect new variants**, like payment methods, file formats or notification channels.

## Known simplifications

- Payments are simulated: each method prints what it would do instead of calling a real API.
- Refunds use the order ID. Real providers refund by **their** transaction ID, and one order can have several payment attempts, so a real `Pay` would return a transaction ID to store.
