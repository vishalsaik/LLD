package main

import "fmt"

type Car struct {
}

func newCar() *Car {
	return &Car{}
}

func (c *Car) Rent() string {
	fmt.Println("Renting a car")
	return "Renting a car"
}

type Bike struct {
}

func newBike() *Bike {
	return &Bike{}
}

func (c *Bike) Rent() string {
	fmt.Println("Renting a Bike")
	return "Renting a Bike"
}

type Truck struct {
}

func newTruck() *Truck {
	return &Truck{}
}

func (c *Truck) Rent() string {
	fmt.Println("Renting a Truck")
	return "Renting a Truck"
}
