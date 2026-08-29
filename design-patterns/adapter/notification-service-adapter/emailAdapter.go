package main

import "fmt"

// SendGrid SDK — sends Email
type SendGridClient struct{}

func (s *SendGridClient) Dispatch(fromEmail, toEmail, subject, htmlBody string) error {
	fmt.Printf("Email adapter Dispatched notifications fromEmail: %s and toEmail : %s \n subject: %s and htmlBody: %s", fromEmail, toEmail, subject, htmlBody)
	return nil
}
