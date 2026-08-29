package main

type PaymentService interface {
	Pay(userid string, amount float64)error
}
