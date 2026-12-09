package shop

import (
	"fmt"
	"time"
)

// RemindAfter is how long an order can stay unpaid before a reminder is sent.
const RemindAfter = 3 * 24 * time.Hour

// UnpaidLister is what ReminderJob needs from an order store.
type UnpaidLister interface {
	ListUnpaid(olderThan time.Duration) ([]Order, error)
}

// SendFunc delivers a message to an email address.
type SendFunc func(email, message string) error

type ReminderJob struct {
	orders UnpaidLister
	send   SendFunc
}

func NewReminderJob(orders UnpaidLister, send SendFunc) *ReminderJob {
	return &ReminderJob{orders: orders, send: send}
}

// Run sends a reminder for every order that has been unpaid for longer than
// RemindAfter. It stops at the first failed send and returns how many
// reminders went out.
func (j *ReminderJob) Run() (int, error) {
	unpaid, err := j.orders.ListUnpaid(RemindAfter)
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
