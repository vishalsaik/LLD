package main

import "fmt"

func main() {
	pizzaBuilder := NewPizzaBuilder()
	pizza, err := pizzaBuilder.SetSize(12, 12).
		SetCrust("Choco").
		AddToppings("gems").Build()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Pizza built successfully: %+v\n", pizza)

	_, err = NewPizzaBuilder().
		SetCrust("thin").
		AddToppings("olives").
		Build()
	fmt.Println("missing size ->", err)
}
