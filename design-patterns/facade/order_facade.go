package main

import "fmt"

// OrderFacade coordinates the four independent subsystems in the correct
// order. It adds no behavior of its own — only sequencing and short-circuit
// failure handling.
type OrderFacade struct {
	inventory    *Inventory
	payment      *Payment
	shipping     *Shipping
	notification *Notification
}

func NewOrderFacade() *OrderFacade {
	return &OrderFacade{
		inventory:    &Inventory{},
		payment:      &Payment{},
		shipping:     &Shipping{},
		notification: &Notification{},
	}
}

func (f *OrderFacade) PlaceOrder(item string, amount float64) error {
	if !f.inventory.CheckStock(item) {
		return fmt.Errorf("%s is out of stock", item)
	}
	if !f.payment.ProcessPayment(amount) {
		return fmt.Errorf("payment failed for amount %.2f", amount)
	}
	tracking := f.shipping.ArrangeShipping(item)
	f.notification.SendConfirmation(item)
	fmt.Printf("order placed for %s, tracking: %s\n", item, tracking)
	return nil
}
