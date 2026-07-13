package main

import "fmt"

type CreditCard struct {
	UUID string
}

func (c *CreditCard) pay(amount int) {
	fmt.Printf("Payment is done using Creditcard amount :: %v %s\n", amount, c.UUID)
}

type Paytm struct {
	Pin string
}

func (c *Paytm) pay(amount int) {
	fmt.Printf("Payment is done using Paytm amount :: %v %s\n", amount, c.Pin)
}

type PayPal struct {
	Id string
}

func (c *PayPal) pay(amount int) {
	fmt.Printf("Payment is done using PAYPAL amount :: %v %v\n", amount, c.Id)
}
