package payment

import (
	"strings"
	"testing"
)

func TestKlarnaValidate(t *testing.T) {
	tests := []struct {
		amount  float64
		wantErr bool
	}{
		{0, true},
		{10, true},
		{34.99, true},
		{35, false}, // the minimum itself is allowed
		{35.01, false},
		{1000, false},
	}
	k := &Klarna{}
	for _, tt := range tests {
		err := k.Validate(tt.amount)
		if (err != nil) != tt.wantErr {
			t.Errorf("Validate(%v) = %v, wantErr %v", tt.amount, err, tt.wantErr)
		}
	}
}

// Fee only calculates. It no longer rejects small orders, so a cart page can
// show the fee for any amount.
func TestKlarnaFee(t *testing.T) {
	tests := []struct {
		name         string
		amount, want float64
	}{
		{"minimum fee applies below €20", 10, 0.50},
		{"2.5% equals the minimum at €20", 20, 0.50},
		{"just above the minimum", 20.4, 0.51},
		{"smallest allowed order rounds up", 35, 0.88}, // 0.875
		{"2.5%", 100, 2.50},
		{"rounds to cents", 123.45, 3.09}, // 3.08625
		{"large order", 1000, 25.00},
	}
	k := &Klarna{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := k.Fee(tt.amount)
			if err != nil {
				t.Fatalf("Fee(%v) unexpected error: %v", tt.amount, err)
			}
			if got != tt.want {
				t.Errorf("Fee(%v) = %v, want %v", tt.amount, got, tt.want)
			}
		})
	}
}

func TestKlarna_ThroughProcessor(t *testing.T) {
	p := NewProcessor()
	p.Register("klarna", &Klarna{})

	if err := p.Pay("klarna", 1, 35); err != nil {
		t.Errorf("Pay(klarna, 35) = %v, want nil", err)
	}

	err := p.Pay("klarna", 2, 34.99)
	if err == nil ||
		!strings.Contains(err.Error(), "invalid payment amount for klarna") ||
		!strings.Contains(err.Error(), "at least €35.00") {
		t.Errorf("Pay(klarna, 34.99) = %v, want order minimum error", err)
	}

	if err := p.Refund("klarna", 1, 35); err != nil {
		t.Errorf("Refund(klarna) = %v, want nil", err)
	}
}
