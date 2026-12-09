// Package isp is the "before" version for the Interface Segregation exercise.
// Every part of the shop depends on the full OrderStore interface, even
// though each one uses only one or two of its methods.
package isp

import (
	"errors"
	"fmt"
	"io"
	"time"
)

type Order struct {
	ID        int64
	Email     string
	Total     float64
	Paid      bool
	CreatedAt time.Time
}

// OrderStore is everything the shop can do with orders.
// The production SQLOrderStore implements all of it.
type OrderStore interface {
	Create(o Order) (int64, error)
	Get(id int64) (Order, error)
	MarkPaid(id int64) error
	Cancel(id int64) error
	ListUnpaid(olderThan time.Duration) ([]Order, error)
	RevenueByMonth(year int) (map[time.Month]float64, error)
	ExportCSV(w io.Writer) error
	DeleteAll() error // only used to clean up between tests
}

// ---------- Checkout: creates orders ----------

type Checkout struct {
	orders OrderStore
}

func NewCheckout(orders OrderStore) *Checkout { return &Checkout{orders: orders} }

func (c *Checkout) PlaceOrder(email string, total float64) (int64, error) {
	if total <= 0 {
		return 0, errors.New("total must be positive")
	}
	return c.orders.Create(Order{Email: email, Total: total, CreatedAt: time.Now()})
}

// ---------- PaymentWebhook: called by the payment provider ----------

type PaymentWebhook struct {
	orders OrderStore
}

func NewPaymentWebhook(orders OrderStore) *PaymentWebhook { return &PaymentWebhook{orders: orders} }

// HandlePaid marks the order as paid. Providers retry webhooks, so a second
// call for the same order is ignored.
func (w *PaymentWebhook) HandlePaid(orderID int64) error {
	o, err := w.orders.Get(orderID)
	if err != nil {
		return err
	}
	if o.Paid {
		return nil
	}
	return w.orders.MarkPaid(orderID)
}

// ---------- ReminderJob: runs every night ----------

type ReminderJob struct {
	orders OrderStore
	send   func(email, message string) error
}

func NewReminderJob(orders OrderStore, send func(email, message string) error) *ReminderJob {
	return &ReminderJob{orders: orders, send: send}
}

// Run emails customers whose order is unpaid after 3 days. It returns how
// many reminders were sent.
func (j *ReminderJob) Run() (int, error) {
	unpaid, err := j.orders.ListUnpaid(3 * 24 * time.Hour)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, o := range unpaid {
		msg := fmt.Sprintf("Order #%d (€%.2f) is still waiting for payment.", o.ID, o.Total)
		if err := j.send(o.Email, msg); err != nil {
			return sent, fmt.Errorf("reminder for order #%d: %w", o.ID, err)
		}
		sent++
	}
	return sent, nil
}

// ---------- RevenueReport: used by finance ----------

type RevenueReport struct {
	orders OrderStore
}

func NewRevenueReport(orders OrderStore) *RevenueReport { return &RevenueReport{orders: orders} }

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
