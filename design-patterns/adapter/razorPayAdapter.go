package main

import "fmt"

type razorClient struct{}

func (c *razorClient) MakePayment(cardNumber string, amountInCents int64) {
	fmt.Printf("razorpay SDK: charged %d cents to %s\n", amountInCents, cardNumber)
}

type razorPay struct {
	cardNumber string
	client     *razorClient
}

func newRazorPay(cardNumber string) *razorPay {
	return &razorPay{cardNumber: cardNumber, client: &razorClient{}}
}

func (s *razorPay) pay(amount int) {
	s.client.MakePayment(s.cardNumber, int64(amount))
	fmt.Printf("paying using razorpay : %d\n", amount)
}
