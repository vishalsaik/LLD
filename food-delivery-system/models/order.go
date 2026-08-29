package models

type Order struct {
	UserId         string  `json:"UserId"`
	UserEmail      string  `json:"UserEmail"`
	OrderId        string  `json:"OrderId"`
	RestaurantName string  `json:"RestaurantName"`
	PaymentProcess string  `json:"PaymentProcess"`
	DeliveryAdd    string  `json:"DeliveryAdd"`
	FoodItem       string  `json:"FoodItem"`
	Amount         float64 `json:"Amount"`
}

type OrderEvent struct {
	OrderId        string
	FoodItem       string
	RestaurantName string
	DeliveryAdd    string
	PrepTime       int
}
