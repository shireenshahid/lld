package order

import (
	"errors"
	"testing"
)

type fakeRepo struct {
	saved int
	err   error
}

func (r *fakeRepo) Save(string, float64) (int64, error) {
	if r.err != nil {
		return 0, r.err
	}
	r.saved++
	return int64(r.saved), nil
}

type fakeMailer struct {
	to, subject, body string
	err               error
}

func (m *fakeMailer) Send(to, subject, body string) error {
	m.to, m.subject, m.body = to, subject, body
	return m.err
}

func TestPlaceOrder(t *testing.T) {
	repo, mailer := &fakeRepo{}, &fakeMailer{}

	id, err := NewService(repo, mailer).PlaceOrder("a@example.com", 48.4)
	if err != nil || id != 1 {
		t.Fatalf("PlaceOrder = %d, %v; want 1, nil", id, err)
	}
	if mailer.to != "a@example.com" || mailer.body != "Thanks for your order #1 (€48.40)." {
		t.Errorf("mail = %q %q", mailer.to, mailer.body)
	}
}

func TestPlaceOrderInvalidTotal(t *testing.T) {
	repo, mailer := &fakeRepo{}, &fakeMailer{}

	if _, err := NewService(repo, mailer).PlaceOrder("a@example.com", 0); err == nil {
		t.Fatal("want error for zero total")
	}
	if repo.saved != 0 || mailer.to != "" {
		t.Error("order saved or mailed despite invalid total")
	}
}

func TestPlaceOrderSaveFails(t *testing.T) {
	saveErr := errors.New("db down")
	mailer := &fakeMailer{}

	_, err := NewService(&fakeRepo{err: saveErr}, mailer).PlaceOrder("a@example.com", 10)
	if !errors.Is(err, saveErr) {
		t.Errorf("err = %v, want %v", err, saveErr)
	}
	if mailer.to != "" {
		t.Error("confirmation sent for an order that wasn't saved")
	}
}

func TestPlaceOrderMailFails(t *testing.T) {
	mailErr := errors.New("smtp down")

	id, err := NewService(&fakeRepo{}, &fakeMailer{err: mailErr}).PlaceOrder("a@example.com", 10)
	if !errors.Is(err, mailErr) || id != 1 {
		t.Errorf("PlaceOrder = %d, %v; want 1 and a wrapped mail error", id, err)
	}
}
