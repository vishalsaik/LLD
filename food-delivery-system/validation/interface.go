package validation

import "lld/food-delivery-system/models"

type OrderHandler interface {
	SetNext(next OrderHandler) OrderHandler
	Validate(req models.Order) error
}
