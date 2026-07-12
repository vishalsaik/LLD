package main

import "fmt"

func main() {
	kinds := []string{KindEmail, KindSms, KindPush, "whatsapp"}

	for _, kind := range kinds {
		n, err := NewNotificationService(kind)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		n.Send("Hello from the simple factory!")
	}
}
