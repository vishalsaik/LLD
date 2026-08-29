package main

import "slices"

type StockMarket struct {
	ticker    string
	price     float64
	oldprice  float64
	observers []Observer
}

func (s *StockMarket) Register(o Observer) {
	s.observers = append(s.observers, o)
}
func (s *StockMarket) Deregister(o Observer) {
	for i, observer := range s.observers {
		if observer == o { // compare interface values directly
			s.observers = slices.Delete(s.observers, i, i+1)
			return
		}
	}
}
func (s *StockMarket) Notify() {
	AllObservers := s.observers
	for _, observer := range AllObservers {
		observer.Update(StockData{
			Ticker:   s.ticker,
			OldPrice: s.oldprice,
			NewPrice: s.price,
		})
	}
}
func (s *StockMarket) SetPrice(newPrice float64) {
	s.oldprice = s.price
	s.price = newPrice
	s.Notify()
}
