package main

import "fmt"

type Payment struct{}

func (p *Payment) ProcessPayment(amount float64) bool {
	fmt.Printf("payment: charging %.2f\n", amount)
	return amount > 0
}
