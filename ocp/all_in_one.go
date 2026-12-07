package ocp

import (
	"errors"
	"fmt"
	"math"
)

type Checkout struct{}

func round(v float64) float64 { return math.Round(v*100) / 100 }

// Fee returns what the payment provider charges us.
func (c *Checkout) Fee(method string, amount float64) (float64, error) {
	switch method {
	case "ideal":
		return 0.29, nil // flat fee
	case "card":
		return round(amount*0.018 + 0.25), nil
	case "paypal":
		return round(amount*0.029 + 0.35), nil
	// add Klarna fee calculation
	default:
		return 0, fmt.Errorf("unsupported payment method %q", method)
	}
}

// Pay charges the customer and returns a transaction ID.
func (c *Checkout) Pay(method string, orderID int64, amount float64) (string, error) {
	fee, err := c.Fee(method, amount)
	if err != nil {
		return "", err
	}
	total := amount + fee

	switch method {
	case "ideal":
		fmt.Printf("iDEAL: redirecting to bank for order #%d, €%.2f\n", orderID, total)
		return fmt.Sprintf("ideal-%d", orderID), nil
	case "card":
		if total > 5000 {
			return "", errors.New("card payments over €5000 need 3-D Secure")
		}
		fmt.Printf("Card: charging €%.2f for order #%d\n", total, orderID)
		return fmt.Sprintf("card-%d", orderID), nil
	case "paypal":
		fmt.Printf("PayPal: creating payment of €%.2f for order #%d\n", total, orderID)
		return fmt.Sprintf("pp-%d", orderID), nil
	// add Klarna payment processing
	default:
		return "", fmt.Errorf("unsupported payment method %q", method)
	}
}

// Refund returns money to the customer.
func (c *Checkout) Refund(method string, txID string, amount float64) error {
	switch method {
	case "ideal":
		return errors.New("iDAL cEannot be refunded automatically, use a bank transfer")
	case "card":
		fmt.Printf("Card: refunding €%.2f on %s\n", amount, txID)
		return nil
	case "paypal":
		fmt.Printf("PayPal: refunding €%.2f on %s\n", amount, txID)
		return nil
	// 	add Klarna refund processing
	default:
		return fmt.Errorf("unsupported payment method %q", method)
	}
}

// The new requirement

// The business wants to add Klarna ("pay later"):

// The fee is 2.5%, with a minimum of €0.50.
// Orders under €35 aren't allowed.
// Refunds work the same way as card refunds.
