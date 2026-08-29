package main

import "fmt"

func main() {
	frontDesk := &FrontDesk{}
	techSupport := &TechSupport{}
	engineer := &Engineer{}

	// Wire the chain left-to-right.
	// SetNext returns next (not the receiver), so each call attaches to the
	// handler just linked in — not always to frontDesk.
	frontDesk.SetNext(techSupport).SetNext(engineer)

	tickets := []Ticket{
		{ID: 1, Priority: 1, Issue: "Password reset"},
		{ID: 2, Priority: 2, Issue: "App crashing on login"},
		{ID: 3, Priority: 4, Issue: "Data corruption in DB"},
		{ID: 4, Priority: 9, Issue: "Complete system outage"},
	}

	for _, t := range tickets {
		result := frontDesk.Process(t)
		fmt.Printf("Ticket #%d (priority %d) → %s\n", t.ID, t.Priority, result)
	}
}
