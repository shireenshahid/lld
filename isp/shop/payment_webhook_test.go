package shop

import (
	"errors"
	"testing"
)

type fakePaidMarker struct {
	orders     map[int64]Order
	getErr     error
	markErr    error
	markedPaid []int64
}

func (f *fakePaidMarker) Get(id int64) (Order, error) {
	if f.getErr != nil {
		return Order{}, f.getErr
	}
	return f.orders[id], nil
}

func (f *fakePaidMarker) MarkPaid(id int64) error {
	f.markedPaid = append(f.markedPaid, id)
	return f.markErr
}

func TestPaymentWebhook_MarksUnpaidOrderPaid(t *testing.T) {
	store := &fakePaidMarker{orders: map[int64]Order{7: {ID: 7}}}

	if err := NewPaymentWebhook(store).HandlePaid(7); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.markedPaid) != 1 || store.markedPaid[0] != 7 {
		t.Errorf("MarkPaid calls = %v, want [7]", store.markedPaid)
	}
}

func TestPaymentWebhook_IgnoresRetryForPaidOrder(t *testing.T) {
	store := &fakePaidMarker{orders: map[int64]Order{7: {ID: 7, Paid: true}}}

	if err := NewPaymentWebhook(store).HandlePaid(7); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.markedPaid) != 0 {
		t.Errorf("MarkPaid called for an order that was already paid")
	}
}

func TestPaymentWebhook_Errors(t *testing.T) {
	getErr := errors.New("not found")
	store := &fakePaidMarker{getErr: getErr}
	if err := NewPaymentWebhook(store).HandlePaid(7); !errors.Is(err, getErr) {
		t.Errorf("Get error: got %v, want %v", err, getErr)
	}
	if len(store.markedPaid) != 0 {
		t.Errorf("MarkPaid called after Get failed")
	}

	markErr := errors.New("write failed")
	store = &fakePaidMarker{orders: map[int64]Order{7: {ID: 7}}, markErr: markErr}
	if err := NewPaymentWebhook(store).HandlePaid(7); !errors.Is(err, markErr) {
		t.Errorf("MarkPaid error: got %v, want %v", err, markErr)
	}
}
