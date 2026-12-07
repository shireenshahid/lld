package payment

import "fmt"

type Processor struct {
	methods map[string]Provider
}

func NewProcessor() *Processor {
	return &Processor{
		methods: make(map[string]Provider),
	}
}

// Register adds a new payment method without modifying existing processor logic.
func (p *Processor) Register(name string, method Provider) {
	p.methods[name] = method
}

func (p *Processor) provider(methodName string) (Provider, error) {
	pm, exists := p.methods[methodName]
	if !exists {
		return nil, fmt.Errorf("unsupported payment method: %s", methodName)
	}
	return pm, nil
}

// Pay charges amount plus the provider's fee.
func (p *Processor) Pay(methodName string, orderID int64, amount float64) error {
	pm, err := p.provider(methodName)
	if err != nil {
		return err
	}

	if v, ok := pm.(Validator); ok {
		if err := v.Validate(amount); err != nil {
			return fmt.Errorf("invalid payment amount for %s: %w", methodName, err)
		}
	}

	fees, err := pm.Fee(amount)
	if err != nil {
		return fmt.Errorf("failed to calculate fees for %s: %w", methodName, err)
	}
	if err := pm.Pay(orderID, amount+fees); err != nil {
		return fmt.Errorf("failed to process payment via %s: %w", methodName, err)
	}
	return nil
}

// Refund returns amount to the customer, if the method supports refunds.
func (p *Processor) Refund(methodName string, orderID int64, amount float64) error {
	pm, err := p.provider(methodName)
	if err != nil {
		return err
	}

	rp, ok := pm.(Refunder)
	if !ok {
		return fmt.Errorf("%s does not support refunds", methodName)
	}
	if err := rp.Refund(orderID, amount); err != nil {
		return fmt.Errorf("failed to refund via %s: %w", methodName, err)
	}
	return nil
}
