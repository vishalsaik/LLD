package main

import "fmt"

func main() {
	var object Notifier = &PlainNotifier{}
	object = &EncryptDecorator{object: object}
	object = &LogDecorator{object: object}
	object = &RetryDecorator{object: object, Retries: 2}
	err := object.Send("Vishal")
	if err != nil {
		fmt.Println("error in sending the message")
	}
}
