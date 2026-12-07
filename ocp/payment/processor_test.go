package payment

import (
	"errors"
	"strings"
	"testing"
)

// fakeProvider records calls so tests can check what the processor did.
// It implements Provider only.
type fakeProvider struct {
	fee     float64
	feeErr  error
	payErr  error
	paid    []payCall
	feeArgs []float64
}

type payCall struct {
	orderID int64
	amount  float64
}

func (f *fakeProvider) Fee(amount float64) (float64, error) {
	f.feeArgs = append(f.feeArgs, amount)
	return f.fee, f.feeErr
}

func (f *fakeProvider) Pay(orderID int64, amount float64) error {
	f.paid = append(f.paid, payCall{orderID, amount})
	return f.payErr
}

// fakeRefundable also implements Refunder.
type fakeRefundable struct {
	fakeProvider
	refundErr error
	refunded  []payCall
}

func (f *fakeRefundable) Refund(orderID int64, amount float64) error {
	f.refunded = append(f.refunded, payCall{orderID, amount})
	return f.refundErr
}

func TestPay_UnknownMethod(t *testing.T) {
	p := NewProcessor()

	err := p.Pay("klarna", 1, 50)

	if err == nil || !strings.Contains(err.Error(), "unsupported payment method: klarna") {
		t.Fatalf("got %v, want unsupported payment method error", err)
	}
}

func TestPay_ChargesAmountPlusFee(t *testing.T) {
	fp := &fakeRefundable{fakeProvider: fakeProvider{fee: 2.05}}
	p := NewProcessor()
	p.Register("card", fp)

	if err := p.Pay("card", 42, 100); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(fp.feeArgs) != 1 || fp.feeArgs[0] != 100 {
		t.Errorf("Fee called with %v, want [100]", fp.feeArgs)
	}
	want := payCall{orderID: 42, amount: 102.05}
	if len(fp.paid) != 1 || fp.paid[0] != want {
		t.Errorf("Pay calls = %v, want [%v]", fp.paid, want)
	}
	if len(fp.refunded) != 0 {
		t.Errorf("a successful payment was refunded: %v", fp.refunded)
	}
}

func TestPay_WorksWithoutRefundSupport(t *testing.T) {
	fp := &fakeProvider{fee: 0.29}
	p := NewProcessor()
	p.Register("ideal", fp)

	if err := p.Pay("ideal", 3, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fp.paid) != 1 {
		t.Errorf("Pay called %d times, want 1", len(fp.paid))
	}
}

func TestRefund_RefundsAmountWithoutFee(t *testing.T) {
	fp := &fakeRefundable{fakeProvider: fakeProvider{fee: 2.05}}
	p := NewProcessor()
	p.Register("card", fp)

	if err := p.Refund("card", 42, 100); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := payCall{orderID: 42, amount: 100}
	if len(fp.refunded) != 1 || fp.refunded[0] != want {
		t.Errorf("Refund calls = %v, want [%v]", fp.refunded, want)
	}
	if len(fp.paid) != 0 || len(fp.feeArgs) != 0 {
		t.Errorf("refund also called Pay %d times and Fee %d times", len(fp.paid), len(fp.feeArgs))
	}
}

func TestRefund_UnknownMethod(t *testing.T) {
	p := NewProcessor()

	err := p.Refund("klarna", 1, 50)

	if err == nil || !strings.Contains(err.Error(), "unsupported payment method: klarna") {
		t.Fatalf("got %v, want unsupported payment method error", err)
	}
}

func TestRefund_MethodWithoutRefundSupport(t *testing.T) {
	p := NewProcessor()
	p.Register("ideal", &fakeProvider{})

	err := p.Refund("ideal", 1, 50)

	if err == nil || err.Error() != "ideal does not support refunds" {
		t.Fatalf("got %v, want %q", err, "ideal does not support refunds")
	}
}

func TestRefund_RefundErrorIsWrapped(t *testing.T) {
	refundErr := errors.New("already refunded")
	fp := &fakeRefundable{refundErr: refundErr}
	p := NewProcessor()
	p.Register("paypal", fp)

	err := p.Refund("paypal", 1, 50)

	if !errors.Is(err, refundErr) {
		t.Fatalf("got %v, want wrapped %v", err, refundErr)
	}
	if !strings.Contains(err.Error(), "failed to refund via paypal") {
		t.Errorf("error %q does not name the step and method", err)
	}
}

func TestPay_FeeErrorStopsBeforePay(t *testing.T) {
	feeErr := errors.New("rate lookup failed")
	fp := &fakeRefundable{fakeProvider: fakeProvider{feeErr: feeErr}}
	p := NewProcessor()
	p.Register("card", fp)

	err := p.Pay("card", 1, 100)

	if !errors.Is(err, feeErr) {
		t.Fatalf("got %v, want wrapped %v", err, feeErr)
	}
	if !strings.Contains(err.Error(), "failed to calculate fees for card") {
		t.Errorf("error %q does not name the step and method", err)
	}
	if len(fp.paid) != 0 {
		t.Errorf("Pay was called %d times after a fee error", len(fp.paid))
	}
}

func TestPay_PayErrorIsWrapped(t *testing.T) {
	payErr := errors.New("card declined")
	fp := &fakeRefundable{fakeProvider: fakeProvider{payErr: payErr}}
	p := NewProcessor()
	p.Register("card", fp)

	err := p.Pay("card", 1, 100)

	if !errors.Is(err, payErr) {
		t.Fatalf("got %v, want wrapped %v", err, payErr)
	}
	if !strings.Contains(err.Error(), "failed to process payment via card") {
		t.Errorf("error %q does not name the step and method", err)
	}
	if len(fp.refunded) != 0 {
		t.Errorf("Refund was called after a failed payment")
	}
}

func TestRegister_SameNameReplacesProvider(t *testing.T) {
	first := &fakeRefundable{}
	second := &fakeRefundable{}
	p := NewProcessor()
	p.Register("card", first)
	p.Register("card", second)

	if err := p.Pay("card", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(first.paid) != 0 || len(second.paid) != 1 {
		t.Errorf("first paid %d times, second %d; want 0 and 1", len(first.paid), len(second.paid))
	}
}

func TestRegister_ProvidersAreIndependent(t *testing.T) {
	card := &fakeRefundable{}
	paypal := &fakeRefundable{}
	p := NewProcessor()
	p.Register("card", card)
	p.Register("paypal", paypal)

	if err := p.Pay("paypal", 7, 20); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(card.paid) != 0 || len(paypal.paid) != 1 {
		t.Errorf("card paid %d times, paypal %d; want 0 and 1", len(card.paid), len(paypal.paid))
	}
}

// fakeValidating also implements Validator.
type fakeValidating struct {
	fakeProvider
	validateErr  error
	validateArgs []float64
}

func (f *fakeValidating) Validate(amount float64) error {
	f.validateArgs = append(f.validateArgs, amount)
	return f.validateErr
}

func TestPay_ValidatorErrorStopsBeforeFeeAndPay(t *testing.T) {
	validateErr := errors.New("too small")
	fp := &fakeValidating{validateErr: validateErr}
	p := NewProcessor()
	p.Register("klarna", fp)

	err := p.Pay("klarna", 1, 10)

	if !errors.Is(err, validateErr) {
		t.Fatalf("got %v, want wrapped %v", err, validateErr)
	}
	if !strings.Contains(err.Error(), "invalid payment amount for klarna") {
		t.Errorf("error %q does not name the step and method", err)
	}
	if len(fp.feeArgs) != 0 || len(fp.paid) != 0 {
		t.Errorf("Fee called %d times and Pay %d times after a validation error", len(fp.feeArgs), len(fp.paid))
	}
}

func TestPay_ValidatorSeesAmountWithoutFee(t *testing.T) {
	fp := &fakeValidating{fakeProvider: fakeProvider{fee: 5}}
	p := NewProcessor()
	p.Register("klarna", fp)

	if err := p.Pay("klarna", 1, 100); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fp.validateArgs) != 1 || fp.validateArgs[0] != 100 {
		t.Errorf("Validate called with %v, want [100]", fp.validateArgs)
	}
	if len(fp.paid) != 1 || fp.paid[0].amount != 105 {
		t.Errorf("Pay calls = %v, want one call with 105", fp.paid)
	}
}
