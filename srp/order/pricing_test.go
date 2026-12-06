package order

import "testing"

// VATRate is a rate (0.21 = 21%), not a multiplier (1.21).
func TestPriceCalculator_Total(t *testing.T) {
	tests := []struct {
		name    string
		vatRate float64
		items   []Item
		want    float64
	}{
		{
			name:    "single item, 21% VAT",
			vatRate: 0.21,
			items:   []Item{{SKU: "A", Price: 100, Qty: 1}},
			want:    121.00,
		},
		{
			name:    "quantities are multiplied",
			vatRate: 0.21,
			items:   []Item{{SKU: "A", Price: 10, Qty: 2}, {SKU: "B", Price: 20, Qty: 1}},
			want:    48.40, // (20 + 20) * 1.21
		},
		{
			name:    "rounds to cents",
			vatRate: 0.21,
			items:   []Item{{SKU: "C", Price: 0.99, Qty: 3}},
			want:    3.59, // 2.97 * 1.21 = 3.5937
		},
		{
			name:    "reduced 9% rate",
			vatRate: 0.09,
			items:   []Item{{SKU: "BOOK", Price: 20, Qty: 1}},
			want:    21.80,
		},
		{
			name:    "zero VAT",
			vatRate: 0,
			items:   []Item{{SKU: "A", Price: 12.50, Qty: 2}},
			want:    25.00,
		},
		{
			name:    "no items",
			vatRate: 0.21,
			items:   nil,
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewPriceCalculator(tt.vatRate).Total(tt.items)
			if got != tt.want {
				t.Errorf("Total() = %.2f, want %.2f", got, tt.want)
			}
		})
	}
}
