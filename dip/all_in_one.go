// Package dip is the "before" version for the Dependency Inversion exercise.
// OrderService creates its own database and mailer, so it depends directly
// on both and can't run without them.
package dip

import (
	"errors"
	"fmt"
)

type PostgresRepo struct {
	dsn    string
	nextID int64
}

func (r *PostgresRepo) Save(email string, total float64) (int64, error) {
	// Pretend this talks to the production database.
	r.nextID++
	fmt.Printf("postgres (%s): INSERT order #%d\n", r.dsn, r.nextID)
	return r.nextID, nil
}

type SMTPMailer struct {
	host string
}

func (m *SMTPMailer) Send(to, subject, body string) error {
	// Pretend this talks to the production mail server.
	fmt.Printf("smtp (%s): to %s: %s\n", m.host, to, subject)
	return nil
}

type OrderService struct {
	repo   *PostgresRepo
	mailer *SMTPMailer
}

func NewOrderService() *OrderService {
	return &OrderService{
		repo:   &PostgresRepo{dsn: "postgres://prod-db:5432/shop"},
		mailer: &SMTPMailer{host: "smtp.shop.com:587"},
	}
}

func (s *OrderService) PlaceOrder(email string, total float64) (int64, error) {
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
