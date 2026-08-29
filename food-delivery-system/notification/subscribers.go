package notification

import (
	"fmt"

	"lld/food-delivery-system/models"
)

type Restaurant struct{}

func (r *Restaurant) Update(event models.OrderEvent) {
	fmt.Printf("[Restaurant] New order received: %s, prep time %d mins\n",
		event.FoodItem, event.PrepTime)
}

type DeliveryAgent struct{}

func (d *DeliveryAgent) Update(event models.OrderEvent) {
	fmt.Printf("[DeliveryAgent] Pickup at %s, deliver to %s\n",
		event.RestaurantName, event.DeliveryAdd)
}

type Customer struct{}

func (c *Customer) Update(event models.OrderEvent) {
	fmt.Printf("[Customer] Order #%s confirmed! Arriving in %d mins\n",
		event.OrderId, event.PrepTime)
}
