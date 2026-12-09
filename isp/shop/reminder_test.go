package shop

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeUnpaidLister struct {
	unpaid    []Order
	err       error
	olderThan time.Duration
}

func (f *fakeUnpaidLister) ListUnpaid(olderThan time.Duration) ([]Order, error) {
	f.olderThan = olderThan
	return f.unpaid, f.err
}

func TestReminderJob_SendsOneReminderPerUnpaidOrder(t *testing.T) {
	store := &fakeUnpaidLister{unpaid: []Order{
		{ID: 1, Email: "a@example.com", Total: 10},
		{ID: 2, Email: "b@example.com", Total: 20.5},
	}}
	var sent []string
	send := func(email, msg string) error {
		sent = append(sent, email+": "+msg)
		return nil
	}

	n, err := NewReminderJob(store, send).Run()

	if err != nil || n != 2 {
		t.Fatalf("Run = %d, %v; want 2, nil", n, err)
	}
	if store.olderThan != RemindAfter {
		t.Errorf("ListUnpaid(%v), want %v", store.olderThan, RemindAfter)
	}
	want := []string{
		"a@example.com: Order #1 (€10.00) is still waiting for payment.",
		"b@example.com: Order #2 (€20.50) is still waiting for payment.",
	}
	if strings.Join(sent, "\n") != strings.Join(want, "\n") {
		t.Errorf("sent\n%s\nwant\n%s", strings.Join(sent, "\n"), strings.Join(want, "\n"))
	}
}

func TestReminderJob_StopsAtFirstSendError(t *testing.T) {
	store := &fakeUnpaidLister{unpaid: []Order{{ID: 1}, {ID: 2}, {ID: 3}}}
	sendErr := errors.New("smtp down")
	calls := 0
	send := func(string, string) error {
		calls++
		if calls == 2 {
			return sendErr
		}
		return nil
	}

	n, err := NewReminderJob(store, send).Run()

	if !errors.Is(err, sendErr) || !strings.Contains(err.Error(), "order #2") {
		t.Errorf("got %v, want wrapped send error naming order #2", err)
	}
	if n != 1 || calls != 2 {
		t.Errorf("sent %d, send called %d times; want 1 and 2", n, calls)
	}
}

func TestReminderJob_ListError(t *testing.T) {
	listErr := errors.New("query failed")
	send := func(string, string) error { t.Error("send called after list failed"); return nil }

	n, err := NewReminderJob(&fakeUnpaidLister{err: listErr}, send).Run()

	if n != 0 || !errors.Is(err, listErr) {
		t.Errorf("Run = %d, %v; want 0, %v", n, err, listErr)
	}
}
