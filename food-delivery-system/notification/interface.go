package notification

import "lld/food-delivery-system/models"

type OrderObserver interface {
	Update(req models.OrderEvent)
}
type OrderPublisher interface {
	DeRegister(observer OrderObserver)
	Register(observer OrderObserver)
	Notify(event models.OrderEvent)
}
