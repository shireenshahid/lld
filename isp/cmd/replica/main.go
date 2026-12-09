package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"lld/isp/shop"
)

func main() {
	primary := shop.NewMemoryStore()
	replica := shop.NewReplicaStore(primary)

	// Writes go to the primary.
	checkout := shop.NewCheckout(primary)
	webhook := shop.NewPaymentWebhook(primary)

	// Reads for finance and the nightly job go to the replica.
	report := shop.NewRevenueReport(replica)
	reminders := shop.NewReminderJob(replica, func(email, msg string) error {
		fmt.Printf("  to %s: %s\n", email, msg)
		return nil
	})

	// This would not compile, because the replica has no Create:
	//   shop.NewCheckout(replica)

	lastWeek := time.Now().AddDate(0, 0, -7)
	primary.Create(shop.Order{Email: "forgetful@example.com", Total: 35.50, CreatedAt: lastWeek})
	id, err := checkout.PlaceOrder("alice@example.com", 49.95)
	if err != nil {
		log.Fatal(err)
	}
	if err := webhook.HandlePaid(id); err != nil {
		log.Fatal(err)
	}

	fmt.Println("== before refresh")
	printState(report, reminders)

	replica.Refresh()

	fmt.Println("\n== after refresh")
	printState(report, reminders)
}

func printState(report *shop.RevenueReport, reminders *shop.ReminderJob) {
	n, err := reminders.Run()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("reminders sent: %d\n", n)
	if err := report.Print(os.Stdout, time.Now().Year()); err != nil {
		log.Fatal(err)
	}
}
