package main

import (
	"fmt"

	"lld/food-delivery-system/facade"
	"lld/food-delivery-system/models"
	"lld/food-delivery-system/payment"
)

func main() {
	f := facade.NewOrderFacade(&payment.UPIHandler{ID: "vishal@upi"})

	order := models.Order{
		UserId:         "Vishal",
		OrderId:        "123",
		UserEmail:      "vishal@gmail.com",
		RestaurantName: "Ruchi Madhuram",
		FoodItem:       "biryani",
		Amount:         500.0,
		DeliveryAdd:    "raidurg",
	}

	if err := f.PlaceOrder(order); err != nil {
		fmt.Println("order failed:", err)
		return
	}
	fmt.Println("order placed successfully")
}
