package main

import "fmt"

// Twilio SDK — sends SMS
type TwilioClient struct{}

func (t *TwilioClient) SendSMS(phoneNumber, body string, accountSID string) bool {
	fmt.Printf("SMS adapter sent messages for phoneNumber %s and body : %s", phoneNumber, body)
	return true
}
