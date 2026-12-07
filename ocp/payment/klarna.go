package payment

import (
	"fmt"
	"math"
)

const (
	klarnaFeeRate  = 0.025
	klarnaMinFee   = 0.50
	klarnaMinOrder = 35.00
)

// Klarna is "pay later". Orders under €35 are not allowed.
type Klarna struct {
	APIKey string
}

var (
	_ Provider  = (*Klarna)(nil)
	_ Refunder  = (*Klarna)(nil)
	_ Validator = (*Klarna)(nil)
)

// Validate rejects orders below Klarna's minimum. The Processor calls it
// before Fee, so Fee can stay a pure calculation.
func (k *Klarna) Validate(amount float64) error {
	if amount < klarnaMinOrder {
		return fmt.Errorf("klarna orders must be at least €%.2f, got €%.2f", klarnaMinOrder, amount)
	}
	return nil
}

// Fee is 2.5%, at least €0.50.
func (k *Klarna) Fee(amount float64) (float64, error) {
	return math.Max(round(amount*klarnaFeeRate), klarnaMinFee), nil
}

func (k *Klarna) Pay(orderID int64, amount float64) error {
	fmt.Printf("Klarna: creating pay-later payment of €%.2f for order #%d\n", amount, orderID)
	return nil
}

// Refund works the same way as card refunds.
func (k *Klarna) Refund(orderID int64, amount float64) error {
	fmt.Printf("Klarna: refunding €%.2f for order #%d\n", amount, orderID)
	return nil
}
