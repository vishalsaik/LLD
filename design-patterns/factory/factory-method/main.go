package main

import "fmt"

func main() {
	// Notice: no switch, no if/else, no string keys. Just a list of
	// factories — each one already knows what it builds.
	factories := []NotifierFactory{
		EmailNotifierFactory{},
		SMSNotifierFactory{},
		PushNotifierFactory{},
	}

	for _, factory := range factories {
		notifier := factory.CreateNotifier()
		if err := notifier.Notify("Hello from the factory method!"); err != nil {
			fmt.Println("error:", err)
		}
	}
}
