package order

import (
	"strings"
	"testing"
)

// Compile-time check: SMTPNotifier must satisfy Notifier.
var _ Notifier = (*SMTPNotifier)(nil)

func TestConfirmationMessage(t *testing.T) {
	msg := string(confirmationMessage("noreply@shop.com", "customer@example.com", 42, 48.4))

	wantParts := []string{
		"From: noreply@shop.com\r\n",
		"To: customer@example.com\r\n",
		"Subject: Order confirmed\r\n",
		"Content-Type: text/plain; charset=UTF-8\r\n",
		"Order #42",
		"€48.40", // always two decimals
	}
	for _, part := range wantParts {
		if !strings.Contains(msg, part) {
			t.Errorf("message missing %q\nfull message:\n%s", part, msg)
		}
	}

	// Headers and body must be separated by an empty line.
	if !strings.Contains(msg, "\r\n\r\n") {
		t.Error("message has no blank line between headers and body")
	}
}

func TestSMTPNotifier_OrderConfirmed_ReturnsErrorWhenServerUnreachable(t *testing.T) {
	// Port 1 on localhost is closed, so the connection is refused immediately.
	n := &SMTPNotifier{Host: "127.0.0.1:1", From: "noreply@shop.com"}

	err := n.OrderConfirmed("customer@example.com", 7, 10)
	if err == nil {
		t.Fatal("OrderConfirmed() = nil, want an error for an unreachable server")
	}
	if !strings.Contains(err.Error(), "order #7") {
		t.Errorf("error %q should mention the order number", err)
	}
}
