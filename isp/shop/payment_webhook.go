package shop

// PaidMarker is what PaymentWebhook needs from an order store.
type PaidMarker interface {
	Get(id int64) (Order, error)
	MarkPaid(id int64) error
}

type PaymentWebhook struct {
	orders PaidMarker
}

func NewPaymentWebhook(orders PaidMarker) *PaymentWebhook {
	return &PaymentWebhook{orders: orders}
}

// HandlePaid marks the order as paid. Providers retry webhooks, so a call
// for an order that is already paid does nothing.
func (w *PaymentWebhook) HandlePaid(orderID int64) error {
	o, err := w.orders.Get(orderID)
	if err != nil {
		return err
	}
	if o.Paid {
		return nil
	}
	return w.orders.MarkPaid(orderID)
}
