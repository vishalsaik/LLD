package main

type FrontDesk struct {
	BaseHandler
}

func (f *FrontDesk) Process(ticket Ticket) string {
	if ticket.Priority <= 1 {
		return "Resolved by FrontDesk"
	}
	return f.Next(ticket)
}

type TechSupport struct {
	BaseHandler
}

func (f *TechSupport) Process(ticket Ticket) string {
	if ticket.Priority <= 3 {
		return "Resolved by TechSupport"
	}
	return f.Next(ticket)
}

type Engineer struct {
	BaseHandler
}

func (f *Engineer) Process(ticket Ticket) string {
	if ticket.Priority <= 5 {
		return "Resolved by Engineer"
	}
	return f.Next(ticket)
}
