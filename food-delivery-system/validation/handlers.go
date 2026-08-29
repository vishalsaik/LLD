package validation

import (
	"fmt"

	"lld/food-delivery-system/models"
)

type StockHandler struct{ BaseHandler }

func (s *StockHandler) Validate(req models.Order) error {
	if req.FoodItem == "" {
		return fmt.Errorf("no food items left: out of stock")
	}
	return s.Next(req)
}

type FraudHandler struct{ BaseHandler }

func (s *FraudHandler) Validate(req models.Order) error {
	if req.Amount > 10000 {
		return fmt.Errorf("ordering with too much money: fraud suspected")
	}
	return s.Next(req)
}

type DistanceHandler struct{ BaseHandler }

func (s *DistanceHandler) Validate(req models.Order) error {
	if req.DeliveryAdd == "restricted" {
		return fmt.Errorf("restricted delivery address: delivery not available")
	}
	return s.Next(req)
}
