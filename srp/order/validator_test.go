package order

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		items   []Item
		wantErr string // "" means no error expected
	}{
		{
			name:  "valid order",
			items: []Item{{SKU: "A", Price: 10, Qty: 1}, {SKU: "B", Price: 5, Qty: 3}},
		},
		{
			name:    "nil items",
			items:   nil,
			wantErr: "at least one item",
		},
		{
			name:    "empty items",
			items:   []Item{},
			wantErr: "at least one item",
		},
		{
			name:    "zero quantity names the SKU",
			items:   []Item{{SKU: "A", Price: 10, Qty: 1}, {SKU: "B", Price: 5, Qty: 0}},
			wantErr: "invalid quantity for B",
		},
		{
			name:    "negative quantity",
			items:   []Item{{SKU: "C", Price: 10, Qty: -2}},
			wantErr: "invalid quantity for C",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.items)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
