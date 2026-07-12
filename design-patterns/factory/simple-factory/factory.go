package main

import (
	"fmt"
	"strings"
)

const (
	KindEmail = "email"
	KindSms   = "sms"
	KindPush  = "push"
)

// NewNotificationService is the simple factory: the only place in this
// package that knows how to map a kind string to a concrete Notification.
func NewNotificationService(kind string) (Notification, error) {
	switch strings.ToLower(kind) {
	case KindEmail:
		return newEmailNotification(), nil
	case KindSms:
		return newSmsNotification(), nil
	case KindPush:
		return newPushNotification(), nil
	default:
		return nil, fmt.Errorf("unknown notification kind: %s", kind)
	}
}
