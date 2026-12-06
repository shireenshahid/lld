package main

import (
	"database/sql"
	"fmt"
	"lld/srp/order"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// The composition root owns the connection: open once, share, close on exit.
	db, err := sql.Open("sqlite3", "shop.db")
	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		return
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Printf("Error connecting to database: %v\n", err)
		return
	}

	repo, err := order.NewSQLiteOrderRepository(db)
	if err != nil {
		fmt.Printf("Error creating order repository: %v\n", err)
		return
	}
	if err := repo.Migrate(); err != nil {
		fmt.Printf("Error creating database schema: %v\n", err)
		return
	}

	service := order.NewOrderService(
		order.NewPriceCalculator(0.21),
		repo,
		&order.SMTPNotifier{Host: "smtp.shop.com:587", From: "noreply@shop.com"},
	)

	items := []order.Item{
		{SKU: "SKU001", Price: 10.0, Qty: 2},
		{SKU: "SKU002", Price: 20.0, Qty: 1},
	}
	orderID, err := service.PlaceOrder("customer@example.com", items)
	if err != nil {
		fmt.Printf("Error placing order: %v\n", err)
		return
	}
	fmt.Printf("Order placed successfully with ID: %d\n", orderID)
}
