package main

import "fmt"

func main() {
	facade := NewOrderFacade()

	fmt.Println("--- successful order ---")
	if err := facade.PlaceOrder("laptop", 999.99); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("\n--- out of stock ---")
	if err := facade.PlaceOrder("out-of-stock-item", 50); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("\n--- payment fails ---")
	if err := facade.PlaceOrder("mouse", -5); err != nil {
		fmt.Println("error:", err)
	}
}
