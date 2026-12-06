package order

import "math"

type PriceCalculator struct{ VATRate float64 }

func NewPriceCalculator(vatRate float64) PriceCalculator {
	return PriceCalculator{VATRate: vatRate}
}

func (p PriceCalculator) Total(items []Item) float64 {
	var subtotal float64
	for _, it := range items {
		subtotal += it.Price * float64(it.Qty)
	}
	total := math.Round(subtotal*(1+p.VATRate)*100) / 100

	return total
}
