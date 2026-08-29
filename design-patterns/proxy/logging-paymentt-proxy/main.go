package main

import "fmt"

func main() {
	var object PaymentService = NewProxy()
	object.Pay("user-1", 500.0)
	object.Pay("user-1", 1500.0)
	err := object.Pay("user-2", 1500000.0)
	if err != nil {
		fmt.Println("payment failed")
		return
	}
}
