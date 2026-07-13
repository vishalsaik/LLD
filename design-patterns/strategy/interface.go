package main

type PaymentStrategy interface {
	pay(amount int) 
}
