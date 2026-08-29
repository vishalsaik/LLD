package main

import "fmt"

type TwilioAdapter struct {
	client     *TwilioClient
	accountSID string
}

func (t *TwilioAdapter) Send(to, message string) error {
	ok := t.client.SendSMS(to, message, t.accountSID)
	if !ok {
		return fmt.Errorf("sms failed")
	}
	return nil
}

type FireBaseAdapter struct {
	client      *FirebaseClient
	deviceToken string
}

func (f *FireBaseAdapter) Send(to, message string) error {
	f.client.PushNotification(f.deviceToken, map[string]string{
		"to":  to,
		"msg": message,
	})
	return nil
}

type EmailAdapter struct {
	client    *SendGridClient
	fromEmail string
	subject   string
}

func (e *EmailAdapter) Send(to, message string) error {
	return e.client.Dispatch(e.fromEmail, to, e.subject, message)
}
