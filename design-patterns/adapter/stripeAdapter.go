package main

import "fmt"

type stripeClient struct{}

func (c *stripeClient) MakePayment(cardNumber string, amountInCents int) {
	fmt.Printf("stripe SDK: charged %d cents to %s\n", amountInCents, cardNumber)
}

type stripe struct {
	cardNumber string
	client     *stripeClient
}

func newStripe(cardNumber string) *stripe {
	return &stripe{cardNumber: cardNumber, client: &stripeClient{}}
}

func (s *stripe) pay(amount int) {
	s.client.MakePayment(s.cardNumber, amount)
	fmt.Printf("paying using stripe : %d\n", amount)
}
