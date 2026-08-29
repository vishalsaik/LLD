package validation

import "lld/food-delivery-system/models"

type BaseHandler struct {
	next OrderHandler
}

func (b *BaseHandler) SetNext(next OrderHandler) OrderHandler {
	b.next = next
	return next
}

func (b *BaseHandler) Next(req models.Order) error {
	if b.next != nil {
		return b.next.Validate(req)
	}
	return nil
}
