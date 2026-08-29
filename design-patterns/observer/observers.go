package main

import "fmt"

type MobileApp struct {
}

func (m *MobileApp) Update(s StockData) {
	drop := (s.OldPrice - s.NewPrice) / s.OldPrice * 100
	if drop > 10 {
		fmt.Println("Alert prices dropped")
	}
}

type EmailService struct {
}

func (m *EmailService) Update(s StockData) {
	if s.NewPrice > 1000 {
		fmt.Println("Sending report because the price crossed 1000")
	}
}

type TradingBot struct {
}

func (m *TradingBot) Update(s StockData) {
	if s.NewPrice < 800 {
		fmt.Println("Buying the signal since price is less than 800")
	}
}
