package main

// Notification is the product interface every concrete channel implements.
// Calling code should depend on this, never on the concrete types below.
type Notification interface {
	Send(message string)
}
