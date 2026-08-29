package main

func (p *PizzaBuilder) SetSize(length, breadth float64) *PizzaBuilder {
	p.pizza.length = length
	p.pizza.breadth = breadth
	return p
}

func (p *PizzaBuilder) SetCrust(crust string) *PizzaBuilder {
	p.pizza.crust = crust
	return p
}

func (p *PizzaBuilder) AddToppings(topping string) *PizzaBuilder {
	p.pizza.Toppings = append(p.pizza.Toppings, topping)
	return p
}
