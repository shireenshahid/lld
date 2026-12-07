package payment

import "testing"

func TestRound(t *testing.T) {
	tests := []struct {
		in, want float64
	}{
		{0, 0},
		{10, 10},
		{1.234, 1.23},
		{1.236, 1.24},
		{-1.236, -1.24},
		{0.29, 0.29},
		{100 * 0.018, 1.8},
	}
	for _, tt := range tests {
		if got := round(tt.in); got != tt.want {
			t.Errorf("round(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
