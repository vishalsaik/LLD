package main

type Ticket struct {
	ID       int
	Priority int
	Issue    string
}

type TicketHandler interface {
	SetNext(next TicketHandler) TicketHandler
	Process(ticket Ticket) string
}
