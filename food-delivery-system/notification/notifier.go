package notification

import "lld/food-delivery-system/models"

type OrderNotifier struct {
	observers []OrderObserver
}

func (n *OrderNotifier) Register(o OrderObserver) {
	n.observers = append(n.observers, o)
}

func (n *OrderNotifier) Deregister(o OrderObserver) {
	for i, observer := range n.observers {
		if observer == o {
			n.observers = append(n.observers[:i], n.observers[i+1:]...)
			return
		}
	}
}

func (n *OrderNotifier) Notify(event models.OrderEvent) {
	for _, observer := range n.observers {
		observer.Update(event)
	}
}
