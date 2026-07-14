package main

func main() {
	selectedMethod := "razorpay"
	var processor PaymentProcessor
	switch selectedMethod {
	case "stripe":
		processor = newStripe("303")
	case "razorpay":
		processor = newRazorPay("606")
	}
	processor.pay(303)
}
