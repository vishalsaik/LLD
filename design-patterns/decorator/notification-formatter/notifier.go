package main

import "fmt"

type PlainNotifier struct{}

func (p *PlainNotifier) Send(message string) error {
	fmt.Printf("[PLAIN MESSAGE] %s\n", message)
	return fmt.Errorf("delivery failed")
}
