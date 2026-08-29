package main

import "fmt"

type Notification struct{}

func (n *Notification) SendConfirmation(item string) {
	fmt.Printf("notification: confirmation sent for %q\n", item)
}
