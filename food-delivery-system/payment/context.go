package payment

import "fmt"

type Context struct {
	strategy Strategy
}

func (p *Context) SetPaymentStrategy(s Strategy) {
	p.strategy = s
}

func (p *Context) ProcessPayment(amount float64) error {
	if p.strategy == nil {
		return fmt.Errorf("no payment strategy set")
	}
	return p.strategy.Pay(amount)
}
