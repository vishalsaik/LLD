package main

type StockData struct {
	Ticker   string
	OldPrice float64
	NewPrice float64
}
type Observer interface {
	Update(data StockData)
}
type Subject interface {
	Register(o Observer)
	DeRegister(o Observer)
	Notify()
}
