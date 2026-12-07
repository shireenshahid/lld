package main

import (
	"fmt"

	"lld/ocp/payment"
)

func main() {
	p := payment.NewProcessor()
	p.Register("ideal", &payment.Ideal{})
	p.Register("card", &payment.Card{})
	p.Register("paypal", &payment.PayPal{})
	p.Register("klarna", &payment.Klarna{})

	payments := []struct {
		method  string
		orderID int64
		amount  float64
	}{
		{"ideal", 1001, 49.95},
		{"card", 1002, 120.00},
		{"paypal", 1003, 75.50},
		{"card", 1004, 6000.00}, // over the card limit
		{"klarna", 1005, 80.00},
		{"klarna", 1006, 20.00},  // under the Klarna minimum
		{"bitcoin", 1007, 80.00}, // not registered
	}
	for _, pay := range payments {
		if err := p.Pay(pay.method, pay.orderID, pay.amount); err != nil {
			fmt.Printf("order #%d: payment failed: %v\n", pay.orderID, err)
		}
	}

	fmt.Println()
	refunds := []struct {
		method  string
		orderID int64
		amount  float64
	}{
		{"card", 1002, 120.00},
		{"paypal", 1003, 25.00}, // partial refund
		{"klarna", 1005, 80.00},
		{"ideal", 1001, 49.95}, // no automatic refunds
	}
	for _, r := range refunds {
		if err := p.Refund(r.method, r.orderID, r.amount); err != nil {
			fmt.Printf("order #%d: refund failed: %v\n", r.orderID, err)
		}
	}
}
