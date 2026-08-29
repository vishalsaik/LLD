package main

type BaseHandler struct {
	next TicketHandler
}

func (b *BaseHandler) SetNext(next TicketHandler) TicketHandler {
	b.next = next
	return next
}
func (b *BaseHandler) Next(ticket Ticket) string {
	if b.next != nil {
		return b.next.Process(ticket)
	} else {
		return "Escalated at this level"
	}
}
