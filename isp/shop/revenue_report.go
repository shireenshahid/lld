package shop

import (
	"fmt"
	"io"
	"time"
)

// RevenueSource is what RevenueReport needs from an order store.
type RevenueSource interface {
	RevenueByMonth(year int) (map[time.Month]float64, error)
}

type RevenueReport struct {
	orders RevenueSource
}

func NewRevenueReport(orders RevenueSource) *RevenueReport {
	return &RevenueReport{orders: orders}
}

// Print writes one line per month, including months without revenue.
func (r *RevenueReport) Print(w io.Writer, year int) error {
	revenue, err := r.orders.RevenueByMonth(year)
	if err != nil {
		return err
	}
	for m := time.January; m <= time.December; m++ {
		fmt.Fprintf(w, "%-9s €%10.2f\n", m, revenue[m])
	}
	return nil
}
