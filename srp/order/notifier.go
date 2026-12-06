package order

import (
	"fmt"
	"net/smtp"
)

type Notifier interface {
	OrderConfirmed(email string, orderID int64, total float64) error
}

// SMTPNotifier delivers order confirmations by email. Auth may be nil for
// servers that accept unauthenticated mail.
type SMTPNotifier struct {
	Host string // host:port, e.g. "smtp.shop.com:587"
	From string
	Auth smtp.Auth
}

func (n *SMTPNotifier) OrderConfirmed(email string, orderID int64, total float64) error {
	msg := confirmationMessage(n.From, email, orderID, total)
	if err := smtp.SendMail(n.Host, n.Auth, n.From, []string{email}, msg); err != nil {
		return fmt.Errorf("send confirmation for order #%d: %w", orderID, err)
	}
	return nil
}

// confirmationMessage builds the email text. It knows nothing about SMTP,
// so the wording can change without touching delivery.
func confirmationMessage(from, to string, orderID int64, total float64) []byte {
	return fmt.Appendf(nil,
		"From: %s\r\nTo: %s\r\nSubject: Order confirmed\r\n"+
			"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"Thanks! Order #%d total: €%.2f\r\n",
		from, to, orderID, total)
}
