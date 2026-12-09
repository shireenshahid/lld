package shop

import (
	"errors"
	"testing"
)

type fakeCreator struct {
	created []Order
	err     error
}

func (f *fakeCreator) Create(o Order) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.created = append(f.created, o)
	return int64(len(f.created)), nil
}

func TestCheckout_PlaceOrder(t *testing.T) {
	store := &fakeCreator{}

	id, err := NewCheckout(store).PlaceOrder("a@example.com", 49.95)

	if err != nil || id != 1 {
		t.Fatalf("PlaceOrder = %d, %v; want 1, nil", id, err)
	}
	if len(store.created) != 1 {
		t.Fatalf("Create called %d times, want 1", len(store.created))
	}
	o := store.created[0]
	if o.Email != "a@example.com" || o.Total != 49.95 || o.Paid {
		t.Errorf("created %+v, want unpaid order for a@example.com of 49.95", o)
	}
}

func TestCheckout_RejectsNonPositiveTotal(t *testing.T) {
	for _, total := range []float64{0, -1} {
		store := &fakeCreator{}
		if _, err := NewCheckout(store).PlaceOrder("a@example.com", total); err == nil {
			t.Errorf("PlaceOrder(total=%v) = nil error, want error", total)
		}
		if len(store.created) != 0 {
			t.Errorf("PlaceOrder(total=%v) created an order", total)
		}
	}
}

func TestCheckout_ReturnsStoreError(t *testing.T) {
	storeErr := errors.New("db down")
	_, err := NewCheckout(&fakeCreator{err: storeErr}).PlaceOrder("a@example.com", 10)
	if !errors.Is(err, storeErr) {
		t.Errorf("got %v, want %v", err, storeErr)
	}
}
