package main

import "fmt"

type RealPayment struct {
}

func (r *RealPayment) Pay(UserId string, amount float64) error {
	if amount > 10000 {
		return fmt.Errorf("Error in payment")
	}
	fmt.Printf("Real user: %s paid this amount: %v  \n", UserId, amount)
	return nil
}
