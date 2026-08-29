package main

func main() {
	market := &StockMarket{ticker: "AAPL", price: 1000}

	mobile := &MobileApp{}
	email := &EmailService{}
	trading := &TradingBot{}

	market.Register(mobile)
	market.Register(email)
	market.Register(trading)

	market.SetPrice(850)  // drop ~15% → MobileApp alerts, TradingBot watches
	market.SetPrice(780)  // drops below 800 → TradingBot buys
	market.SetPrice(1100) // crosses 1000 → EmailService sends report

	// deregister email, fire one more
	market.Deregister(email)
	market.SetPrice(750)
}
