package main

// EmailNotifierFactory is the "factory method" for EmailNotifier.
// It exists only to satisfy NotifierFactory — nothing else in this
// package needs to know EmailNotifier exists.
type EmailNotifierFactory struct{}

func (EmailNotifierFactory) CreateNotifier() Notifier {
	return EmailNotifier{}
}

// SMSNotifierFactory is the "factory method" for SMSNotifier.
type SMSNotifierFactory struct{}

func (SMSNotifierFactory) CreateNotifier() Notifier {
	return SMSNotifier{}
}

// PushNotifierFactory is the "factory method" for PushNotifier.
type PushNotifierFactory struct{}

func (PushNotifierFactory) CreateNotifier() Notifier {
	return PushNotifier{}
}
