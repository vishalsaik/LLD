package main

import "fmt"

func main() {
	senders := []MessageSender{
		&TwilioAdapter{client: &TwilioClient{}, accountSID: "SID123"},
		&EmailAdapter{client: &SendGridClient{}, fromEmail: "noreply@food.com", subject: "Order Update"},
		&FireBaseAdapter{client: &FirebaseClient{}, deviceToken: "device-abc"},
	}
	for _, s := range senders {
		if err := s.Send("user@email.com", "Your order is confirmed!"); err != nil {
			fmt.Println("failed:", err)
		}
	}
}
