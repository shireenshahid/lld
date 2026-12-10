package main

import (
	"fmt"
	"log"
	"os"

	"lld/dip/email"
	"lld/dip/memdb"
	"lld/dip/order"
)

func main() {
	db := &memdb.Store{}
	svc := order.NewService(db, email.Console{W: os.Stdout})

	if _, err := svc.PlaceOrder("alice@example.com", 48.40); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\norders in db:")
	for _, o := range db.All() {
		fmt.Printf("  #%d %s €%.2f\n", o.ID, o.Email, o.Total)
	}
}
