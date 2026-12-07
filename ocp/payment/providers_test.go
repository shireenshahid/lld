package payment

import "testing"

func TestProviderFees(t *testing.T) {
	tests := []struct {
		name     string
		provider Provider
		amount   float64
		want     float64
	}{
		{"ideal is flat", &Ideal{}, 100, 0.29},
		{"ideal ignores amount", &Ideal{}, 2500, 0.29},
		{"card 1.8% + 0.25", &Card{}, 100, 2.05},
		{"card rounds to cents", &Card{}, 33.33, 0.85},
		{"paypal 2.9% + 0.35", &PayPal{}, 100, 3.25},
		{"paypal rounds to cents", &PayPal{}, 33.33, 1.32},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.provider.Fee(tt.amount)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Fee(%v) = %v, want %v", tt.amount, got, tt.want)
			}
		})
	}
}

func TestCardPay_Limit(t *testing.T) {
	c := &Card{}
	if err := c.Pay(1, 5000); err != nil {
		t.Errorf("Pay(5000) = %v, want nil (limit is inclusive)", err)
	}
	if err := c.Pay(1, 5000.01); err == nil {
		t.Error("Pay(5000.01) = nil, want 3-D Secure error")
	}
}

func TestProcessor_WithRealProviders(t *testing.T) {
	p := NewProcessor()
	p.Register("ideal", &Ideal{})
	p.Register("card", &Card{})
	p.Register("paypal", &PayPal{})

	for _, m := range []string{"ideal", "card", "paypal"} {
		if err := p.Pay(m, 1, 50); err != nil {
			t.Errorf("Pay(%s) = %v", m, err)
		}
	}
	for _, m := range []string{"card", "paypal"} {
		if err := p.Refund(m, 1, 50); err != nil {
			t.Errorf("Refund(%s) = %v", m, err)
		}
	}
	if err := p.Refund("ideal", 1, 50); err == nil {
		t.Error("Refund(ideal) = nil, want unsupported error")
	}
	// The fee is added before the limit check: 4995 + 90.16 is over 5000.
	if err := p.Pay("card", 2, 4995); err == nil {
		t.Error("Pay(card, 4995) = nil, want limit error once the fee is added")
	}
}
