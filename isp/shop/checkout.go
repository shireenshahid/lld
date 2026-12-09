package shop

import "errors"

// OrderCreator is what Checkout needs from an order store.
type OrderCreator interface {
	Create(o Order) (int64, error)
}

type Checkout struct {
	orders OrderCreator
}

func NewCheckout(orders OrderCreator) *Checkout {
	return &Checkout{orders: orders}
}

// PlaceOrder creates an unpaid order and returns its ID.
func (c *Checkout) PlaceOrder(email string, total float64) (int64, error) {
	if total <= 0 {
		return 0, errors.New("total must be positive")
	}
	return c.orders.Create(Order{Email: email, Total: total})
}
