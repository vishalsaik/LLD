package main

import "fmt"

type PizzaBuilder struct {
	pizza *Pizza
}

func NewPizzaBuilder() *PizzaBuilder {
	return &PizzaBuilder{
		&Pizza{},
	}
}
func (p *PizzaBuilder) Build() (*Pizza, error) {
	if p.pizza.length == 0 || p.pizza.breadth == 0 {
		return nil, fmt.Errorf("size is required")
	}
	if p.pizza.crust == "" {
		return nil, fmt.Errorf("crust is required")
	}
	return p.pizza, nil
}
