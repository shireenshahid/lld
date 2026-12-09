package isp

import (
	"io"
	"testing"
	"time"
)

// To test ReminderJob we need a fake OrderStore. ReminderJob only calls
// ListUnpaid, but the fake has to implement all eight methods anyway.
type fakeOrders struct {
	unpaid []Order
}

func (f *fakeOrders) ListUnpaid(time.Duration) ([]Order, error) { return f.unpaid, nil }

// Everything below exists only to satisfy OrderStore.
func (f *fakeOrders) Create(Order) (int64, error)                        { panic("not used") }
func (f *fakeOrders) Get(int64) (Order, error)                           { panic("not used") }
func (f *fakeOrders) MarkPaid(int64) error                               { panic("not used") }
func (f *fakeOrders) Cancel(int64) error                                 { panic("not used") }
func (f *fakeOrders) RevenueByMonth(int) (map[time.Month]float64, error) { panic("not used") }
func (f *fakeOrders) ExportCSV(io.Writer) error                          { panic("not used") }
func (f *fakeOrders) DeleteAll() error                                   { panic("not used") }

func TestReminderJob(t *testing.T) {
	orders := &fakeOrders{unpaid: []Order{
		{ID: 1, Email: "a@example.com", Total: 10},
		{ID: 2, Email: "b@example.com", Total: 20},
	}}
	var sentTo []string
	send := func(email, _ string) error {
		sentTo = append(sentTo, email)
		return nil
	}

	n, err := NewReminderJob(orders, send).Run()
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || len(sentTo) != 2 {
		t.Errorf("sent %d reminders to %v, want 2", n, sentTo)
	}
}
