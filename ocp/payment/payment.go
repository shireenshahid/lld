package payment

import "math"

// Provider is a payment method. Add a new method by implementing this
// interface and registering it on a Processor; the Processor never changes.
type Provider interface {
	Fee(amount float64) (float64, error)
	Pay(orderID int64, amount float64) error
}

// Refunder is optional. Providers that cannot refund automatically
// (such as iDEAL) simply do not implement it.
type Refunder interface {
	Refund(orderID int64, amount float64) error
}

// Validator is optional. Providers with rules about the order amount
// (such as Klarna's minimum) implement it; Pay checks it before the fee.
type Validator interface {
	Validate(amount float64) error
}

func round(v float64) float64 { return math.Round(v*100) / 100 }
