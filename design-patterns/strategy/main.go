package main

import "fmt"

func main() {
	processor := &PaymentProcessor{amount: 500}

	// Swapping the strategy at runtime — ProcessPayment itself never changes.
	processor.SetPaymentstrategy(&CreditCard{UUID: "card-1234"})
	if err := processor.ProcessPayment(); err != nil {
		fmt.Println("error:", err)
	}

	processor.SetPaymentstrategy(&Paytm{Pin: "1234"})
	if err := processor.ProcessPayment(); err != nil {
		fmt.Println("error:", err)
	}

	processor.SetPaymentstrategy(&PayPal{Id: "user@example.com"})
	if err := processor.ProcessPayment(); err != nil {
		fmt.Println("error:", err)
	}

	// No strategy set — must fail with a clear error, not panic.
	unset := &PaymentProcessor{amount: 100}
	if err := unset.ProcessPayment(); err != nil {
		fmt.Println("error:", err)
	}
}
