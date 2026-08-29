package main

import "fmt"

func main() {
	manager := &Manager{}
	director := &Director{}
	vp := &VP{}

	// SetNext returns "next", not the receiver — that's what makes this
	// chain left-to-right instead of everything attaching after manager.
	manager.SetNext(director).SetNext(vp)

	amounts := []float64{500, 3000, 15000, 50000}
	for _, amount := range amounts {
		fmt.Printf("request for %.0f -> %s\n", amount, manager.Approve(amount))
	}
}
