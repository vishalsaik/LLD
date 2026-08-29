package main

import "fmt"

type movieFacade struct {
	SeatManager      *SeatManager
	PricingEngine    *PricingEngine
	PaymentProcessor *PaymentProcessor
	TicketGen        *TicketGen
	EmailService     *EmailService
}

func NewMovieFacade() *movieFacade {
	return &movieFacade{
		SeatManager:      &SeatManager{},
		PricingEngine:    &PricingEngine{},
		PaymentProcessor: &PaymentProcessor{},
		TicketGen:        &TicketGen{},
		EmailService:     &EmailService{},
	}
}

func (m *movieFacade) BookTicket(movie, seat, showType, userEmail string, basePrice float64) error {
	if !m.SeatManager.IsAvailable(movie, seat) {
		return fmt.Errorf("no seats available for this movie")
	}
	basePriceAmount := m.PricingEngine.Calculate(basePrice, showType)
	if !m.PaymentProcessor.Charge(userEmail, basePriceAmount) {
		return fmt.Errorf("Payment Failed...")
	}
	ticket := m.TicketGen.Generate(movie, seat)
	m.EmailService.Send(userEmail, ticket)
	return nil
}
