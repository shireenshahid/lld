package order

import (
	"errors"
	"testing"
)

// --- Fakes -----------------------------------------------------------------
// OrderService depends on interfaces, so tests can swap the real database and
// mail server for these in-memory fakes.

type fakeRepo struct {
	calls      int
	savedEmail string
	savedTotal float64
	nextID     int64
	err        error
}

func (f *fakeRepo) Save(email string, total float64) (int64, error) {
	f.calls++
	if f.err != nil {
		return 0, f.err
	}
	f.savedEmail, f.savedTotal = email, total
	return f.nextID, nil
}

type fakeNotifier struct {
	calls   int
	email   string
	orderID int64
	total   float64
	err     error
}

func (f *fakeNotifier) OrderConfirmed(email string, orderID int64, total float64) error {
	f.calls++
	f.email, f.orderID, f.total = email, orderID, total
	return f.err
}

// --- Tests -----------------------------------------------------------------

var validItems = []Item{{SKU: "A", Price: 10, Qty: 2}, {SKU: "B", Price: 20, Qty: 1}}

func TestPlaceOrder_Success(t *testing.T) {
	pricing := NewPriceCalculator(0.21)
	repo := &fakeRepo{nextID: 99}
	notifier := &fakeNotifier{}
	svc := NewOrderService(pricing, repo, notifier)

	id, err := svc.PlaceOrder("customer@example.com", validItems)
	if err != nil {
		t.Fatalf("PlaceOrder() unexpected error: %v", err)
	}
	if id != 99 {
		t.Errorf("PlaceOrder() id = %d, want 99 (the ID from the repository)", id)
	}

	// The service must pass the calculator's total through unchanged.
	wantTotal := pricing.Total(validItems)
	if repo.calls != 1 || repo.savedEmail != "customer@example.com" || repo.savedTotal != wantTotal {
		t.Errorf("repo got calls=%d email=%q total=%v, want 1, %q, %v",
			repo.calls, repo.savedEmail, repo.savedTotal, "customer@example.com", wantTotal)
	}
	if notifier.calls != 1 || notifier.orderID != 99 || notifier.total != wantTotal {
		t.Errorf("notifier got calls=%d id=%d total=%v, want 1, 99, %v",
			notifier.calls, notifier.orderID, notifier.total, wantTotal)
	}
}

func TestPlaceOrder_InvalidItems_SavesNothing(t *testing.T) {
	repo, notifier := &fakeRepo{}, &fakeNotifier{}
	svc := NewOrderService(NewPriceCalculator(0.21), repo, notifier)

	_, err := svc.PlaceOrder("customer@example.com", nil)
	if err == nil {
		t.Fatal("PlaceOrder() = nil error, want validation error")
	}
	if repo.calls != 0 {
		t.Errorf("repo.Save called %d times, want 0", repo.calls)
	}
	if notifier.calls != 0 {
		t.Errorf("notifier called %d times, want 0", notifier.calls)
	}
}

func TestPlaceOrder_SaveFails_NoEmail(t *testing.T) {
	dbErr := errors.New("disk full")
	repo, notifier := &fakeRepo{err: dbErr}, &fakeNotifier{}
	svc := NewOrderService(NewPriceCalculator(0.21), repo, notifier)

	id, err := svc.PlaceOrder("customer@example.com", validItems)
	if !errors.Is(err, dbErr) {
		t.Fatalf("PlaceOrder() error = %v, want %v", err, dbErr)
	}
	if id != 0 {
		t.Errorf("PlaceOrder() id = %d, want 0 when saving fails", id)
	}
	if notifier.calls != 0 {
		t.Errorf("notifier called %d times, want 0: never email about an unsaved order", notifier.calls)
	}
}

func TestPlaceOrder_EmailFails_OrderStillSaved(t *testing.T) {
	mailErr := errors.New("smtp timeout")
	repo := &fakeRepo{nextID: 7}
	notifier := &fakeNotifier{err: mailErr}
	svc := NewOrderService(NewPriceCalculator(0.21), repo, notifier)

	id, err := svc.PlaceOrder("customer@example.com", validItems)
	if !errors.Is(err, mailErr) {
		t.Fatalf("PlaceOrder() error = %v, want it to wrap %v", err, mailErr)
	}
	if id != 7 {
		t.Errorf("PlaceOrder() id = %d, want 7: the caller needs the ID of the saved order", id)
	}
	if repo.calls != 1 {
		t.Errorf("repo.Save called %d times, want 1", repo.calls)
	}
}
