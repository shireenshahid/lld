package srp

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/smtp"

	_ "github.com/mattn/go-sqlite3"
)

type Item struct {
	SKU   string
	Price float64
	Qty   int
}

type OrderService struct{}

func (s *OrderService) PlaceOrder(customerEmail string, items []Item) (int64, error) {
	// 1. Validate
	if len(items) == 0 {
		return 0, errors.New("order must contain at least one item")
	}
	for _, it := range items {
		if it.Qty <= 0 {
			return 0, fmt.Errorf("invalid quantity for %s", it.SKU)
		}
	}

	// 2. Calculate total (with 21% VAT)
	var subtotal float64
	for _, it := range items {
		subtotal += it.Price * float64(it.Qty)
	}
	total := math.Round(subtotal*1.21*100) / 100

	// 3. Save to database
	db, err := sql.Open("sqlite3", "shop.db")
	if err != nil {
		return 0, err
	}
	defer db.Close()

	res, err := db.Exec("INSERT INTO orders (email, total) VALUES (?, ?)", customerEmail, total)
	if err != nil {
		return 0, err
	}
	orderID, _ := res.LastInsertId()

	// 4. Send confirmation email
	msg := []byte(fmt.Sprintf("Subject: Order confirmed\r\n\r\nThanks! Order #%d total: €%.2f", orderID, total))
	err = smtp.SendMail("smtp.shop.com:587", nil, "noreply@shop.com", []string{customerEmail}, msg)
	if err != nil {
		return orderID, fmt.Errorf("order saved but email failed: %w", err)
	}

	return orderID, nil
}
