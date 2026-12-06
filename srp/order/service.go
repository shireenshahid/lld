package order

import "fmt"

type OrderService struct {
	pricing  PriceCalculator
	repo     OrderRepository
	notifier Notifier
}

func NewOrderService(p PriceCalculator, r OrderRepository, n Notifier) *OrderService {
	return &OrderService{pricing: p, repo: r, notifier: n}
}

func (s *OrderService) PlaceOrder(email string, items []Item) (int64, error) {
	if err := Validate(items); err != nil {
		return 0, err
	}
	total := s.pricing.Total(items)
	id, err := s.repo.Save(email, total)
	if err != nil {
		return 0, err
	}
	if err := s.notifier.OrderConfirmed(email, id, total); err != nil {
		return id, fmt.Errorf("order saved but email failed: %w", err)
	}
	return id, nil
}
