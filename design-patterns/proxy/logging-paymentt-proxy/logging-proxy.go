package main

import "fmt"

type Proxy struct {
	realStruct PaymentService
	cache      map[string]bool
}

func NewProxy() *Proxy {
	return &Proxy{
		cache: make(map[string]bool),
	}
}

func (p *Proxy) Pay(UserId string, amount float64) error {
	key := fmt.Sprintf("%s:%.2f", UserId, amount)
	if p.cache[key] {
		fmt.Printf("duplicate payment blocked — UserId: %s amount: %.2f\n", UserId, amount)
		return nil
	}
	if p.realStruct == nil {
		p.realStruct = &RealPayment{}
	}
	err := p.realStruct.Pay(UserId, amount)
	if err != nil {
		return err
	}
	p.cache[key] = true
	return nil
}
