package payment

import "fmt"

type PayPal struct {
	APIKey string
}

var (
	_ Provider = (*PayPal)(nil)
	_ Refunder = (*PayPal)(nil)
)

// Fee is 2.9% plus €0.35.
func (p *PayPal) Fee(amount float64) (float64, error) {
	return round(amount*0.029 + 0.35), nil
}

func (p *PayPal) Pay(orderID int64, amount float64) error {
	fmt.Printf("PayPal: creating payment of €%.2f for order #%d\n", amount, orderID)
	return nil
}

func (p *PayPal) Refund(orderID int64, amount float64) error {
	fmt.Printf("PayPal: refunding €%.2f for order #%d\n", amount, orderID)
	return nil
}
