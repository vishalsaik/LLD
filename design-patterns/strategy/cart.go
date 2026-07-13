package main

import "errors"

type PaymentProcessor struct {
	strategy PaymentStrategy
	amount   int
}

func (p *PaymentProcessor) SetPaymentstrategy(s PaymentStrategy) {
	p.strategy = s
}

func (c *PaymentProcessor) ProcessPayment() error {
	if c.strategy == nil {
		return errors.New("no payment strategy set")
	}
	c.strategy.pay(c.amount)
	return nil
}
