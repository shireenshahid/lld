package order

import (
	"errors"
	"fmt"
)

// Repository stores orders.
type Repository interface {
	Save(email string, total float64) (int64, error)
}

// Mailer sends email.
type Mailer interface {
	Send(to, subject, body string) error
}

type Service struct {
	repo   Repository
	mailer Mailer
}

func NewService(repo Repository, mailer Mailer) *Service {
	return &Service{repo: repo, mailer: mailer}
}

// PlaceOrder saves the order and emails a confirmation. If only the email
// fails, the order ID is still returned.
func (s *Service) PlaceOrder(email string, total float64) (int64, error) {
	if total <= 0 {
		return 0, errors.New("total must be positive")
	}
	id, err := s.repo.Save(email, total)
	if err != nil {
		return 0, err
	}
	body := fmt.Sprintf("Thanks for your order #%d (€%.2f).", id, total)
	if err := s.mailer.Send(email, "Order confirmed", body); err != nil {
		return id, fmt.Errorf("order saved but email failed: %w", err)
	}
	return id, nil
}
