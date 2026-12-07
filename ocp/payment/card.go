package payment

import (
	"errors"
	"fmt"
)

// cardLimit is the most we charge a card without 3-D Secure.
const cardLimit = 5000

type Card struct {
	APIKey string
}

var (
	_ Provider = (*Card)(nil)
	_ Refunder = (*Card)(nil)
)

// Fee is 1.8% plus €0.25.
func (c *Card) Fee(amount float64) (float64, error) {
	return round(amount*0.018 + 0.25), nil
}

func (c *Card) Pay(orderID int64, amount float64) error {
	if amount > cardLimit {
		return errors.New("card payments over €5000 need 3-D Secure")
	}
	fmt.Printf("Card: charging €%.2f for order #%d\n", amount, orderID)
	return nil
}

func (c *Card) Refund(orderID int64, amount float64) error {
	fmt.Printf("Card: refunding €%.2f for order #%d\n", amount, orderID)
	return nil
}
