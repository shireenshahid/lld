package payment

import "fmt"

// Ideal does not implement Refunder: iDEAL refunds go by bank transfer.
type Ideal struct {
	APIKey string
}

var _ Provider = (*Ideal)(nil)

// Fee is a flat €0.29.
func (i *Ideal) Fee(amount float64) (float64, error) {
	return 0.29, nil
}

func (i *Ideal) Pay(orderID int64, amount float64) error {
	fmt.Printf("iDEAL: redirecting to bank for order #%d, €%.2f\n", orderID, amount)
	return nil
}
