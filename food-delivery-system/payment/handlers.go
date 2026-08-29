package payment

import "fmt"

type CashHandler struct{}

func (c *CashHandler) Pay(amount float64) error {
	fmt.Printf("Paid ₹%.0f via Cash\n", amount)
	return nil
}

type UPIHandler struct {
	ID string
}

func (c *UPIHandler) Pay(amount float64) error {
	if c.ID == "" {
		return fmt.Errorf("invalid UPI ID")
	}
	fmt.Printf("Paid ₹%.0f via UPI\n", amount)
	return nil
}

type CreditCardHandler struct {
	CardNumber string
	CVV        string
}

func (c *CreditCardHandler) Pay(amount float64) error {
	if c.CardNumber == "" {
		return fmt.Errorf("invalid card number")
	}
	if c.CVV == "" {
		return fmt.Errorf("invalid CVV")
	}
	fmt.Printf("Paid ₹%.0f via Credit Card ending %s\n", amount, c.CardNumber[len(c.CardNumber)-4:])
	return nil
}
