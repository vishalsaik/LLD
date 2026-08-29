package main

import (
	"fmt"
	"strconv"
	"sync"
)

type SeatManager struct {
}

func (s *SeatManager) IsAvailable(movie, seat string) bool {
	if movie == "paradise" {
		return false
	} else if movie == "liger" {
		return true
	}
	return true
}

type PricingEngine struct {
}

func (s *PricingEngine) Calculate(base float64, showType string) float64 {
	if showType == "night" {
		return base*100 + 50
	} else if showType == "matinee" {
		return base * 50
	}
	return 0
}

type PaymentProcessor struct {
}

func (p *PaymentProcessor) Charge(email string, amount float64) bool {
	if email != "" && amount > 0 {
		return true
	}
	return false
}

type TicketGen struct {
}

var ticketLock sync.Mutex
var ticketId int = 0

func (t *TicketGen) Generate(movie, seat string) string {
	ticketLock.Lock()
	ticketId = ticketId + 1
	ticketLock.Unlock()
	ticket := movie + seat + "-" + strconv.Itoa(ticketId)
	return ticket
}

type EmailService struct{}

func (e *EmailService) Send(email, bookingID string) {
	fmt.Printf("This TicketID %s belongs to %s", bookingID, email)
}
