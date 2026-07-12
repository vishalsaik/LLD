package main

import "fmt"

// Email sends notifications via email.
type Email struct {
	Name    string
	Address string
}

func newEmailNotification() *Email {
	return &Email{}
}

func (e *Email) Send(message string) {
	fmt.Printf("Email: %s\n", message)
}

// Sms sends notifications via SMS.
type Sms struct {
	Number string
}

func newSmsNotification() *Sms {
	return &Sms{}
}

func (s *Sms) Send(message string) {
	fmt.Printf("SMS: %s\n", message)
}

// Push sends notifications via push notification.
type Push struct {
	DeviceToken string
}

func newPushNotification() *Push {
	return &Push{}
}

func (p *Push) Send(message string) {
	fmt.Printf("Push: %s\n", message)
}
