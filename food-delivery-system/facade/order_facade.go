package facade

import (
	"lld/food-delivery-system/models"
	"lld/food-delivery-system/notification"
	"lld/food-delivery-system/payment"
	"lld/food-delivery-system/validation"
)

type OrderFacade struct {
	payment  *payment.Context
	chain    validation.OrderHandler
	notifier *notification.OrderNotifier
}

func NewOrderFacade(strategy payment.Strategy) *OrderFacade {
	ctx := &payment.Context{}
	ctx.SetPaymentStrategy(strategy)

	stock := &validation.StockHandler{}
	fraud := &validation.FraudHandler{}
	distance := &validation.DistanceHandler{}
	stock.SetNext(fraud).SetNext(distance)

	notifier := &notification.OrderNotifier{}
	notifier.Register(&notification.Restaurant{})
	notifier.Register(&notification.DeliveryAgent{})
	notifier.Register(&notification.Customer{})

	return &OrderFacade{
		payment:  ctx,
		chain:    stock,
		notifier: notifier,
	}
}

func (f *OrderFacade) PlaceOrder(order models.Order) error {
	if err := f.payment.ProcessPayment(order.Amount); err != nil {
		return err
	}
	if err := f.chain.Validate(order); err != nil {
		return err
	}
	f.notifier.Notify(models.OrderEvent{
		OrderId:        order.OrderId,
		FoodItem:       order.FoodItem,
		RestaurantName: order.RestaurantName,
		DeliveryAdd:    order.DeliveryAdd,
		PrepTime:       30,
	})
	return nil
}
