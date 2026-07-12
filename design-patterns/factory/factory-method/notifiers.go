package main

import "fmt"

// EmailNotifier is a concrete product.
type EmailNotifier struct{}

func (EmailNotifier) Notify(message string) error {
	fmt.Printf("Email: %s\n", message)
	return nil
}

// SMSNotifier is a concrete product.
type SMSNotifier struct{}

func (SMSNotifier) Notify(message string) error {
	fmt.Printf("SMS: %s\n", message)
	return nil
}

// PushNotifier is a concrete product.
type PushNotifier struct{}

func (PushNotifier) Notify(message string) error {
	fmt.Printf("Push: %s\n", message)
	return nil
}
