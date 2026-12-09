package main

import (
	"fmt"
	"os"
	"time"

	"lld/isp/shop"
)

func main() {
	// One store, four consumers. Each one only sees the methods it asks for.
	store := shop.NewMemoryStore()

	checkout := shop.NewCheckout(store)                // Create
	webhook := shop.NewPaymentWebhook(store)           // Get, MarkPaid
	reminders := shop.NewReminderJob(store, printMail) // ListUnpaid
	report := shop.NewRevenueReport(store)             // RevenueByMonth

	// Backdated orders so the reminder job has something to find.
	lastWeek := time.Now().AddDate(0, 0, -7)
	oldPaid, _ := store.Create(shop.Order{Email: "old-paid@example.com", Total: 120, CreatedAt: lastWeek})
	store.Create(shop.Order{Email: "forgetful@example.com", Total: 35.50, CreatedAt: lastWeek})
	must(webhook.HandlePaid(oldPaid))

	fmt.Println("== Checkout")
	id1, err := checkout.PlaceOrder("alice@example.com", 49.95)
	must(err)
	id2, err := checkout.PlaceOrder("bob@example.com", 15.00)
	must(err)
	fmt.Printf("placed orders #%d and #%d\n", id1, id2)
	if _, err := checkout.PlaceOrder("carol@example.com", 0); err != nil {
		fmt.Printf("rejected order: %v\n", err)
	}

	fmt.Println("\n== Payment webhook")
	must(webhook.HandlePaid(id1))
	must(webhook.HandlePaid(id1)) // provider retry: ignored
	fmt.Printf("order #%d marked paid (retry ignored)\n", id1)
	if err := webhook.HandlePaid(999); err != nil {
		fmt.Printf("webhook for unknown order: %v\n", err)
	}

	fmt.Println("\n== Nightly reminders")
	n, err := reminders.Run()
	must(err)
	fmt.Printf("%d reminder(s) sent\n", n)

	fmt.Printf("\n== Revenue %d\n", time.Now().Year())
	must(report.Print(os.Stdout, time.Now().Year()))

	fmt.Println("\n== CSV export")
	must(store.ExportCSV(os.Stdout))
}

func printMail(email, message string) error {
	fmt.Printf("to %s: %s\n", email, message)
	return nil
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
