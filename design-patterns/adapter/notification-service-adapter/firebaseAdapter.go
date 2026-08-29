package main

import "fmt"

// Firebase SDK — sends Push notification
type FirebaseClient struct{}

func (f *FirebaseClient) PushNotification(deviceToken string, payload map[string]string) {
	fmt.Printf("firebase adapter pushed notifications for Device token %s and payload : %+v", deviceToken, payload)
}
