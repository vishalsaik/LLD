package main

import "fmt"

type EncryptDecorator struct {
	object Notifier
}

func (e *EncryptDecorator) Send(message string) error {
	encrypted := "[ENCRYPTED] " + message
	return e.object.Send(encrypted)
}

type LogDecorator struct {
	object Notifier
}

func (e *LogDecorator) Send(message string) error {
	fmt.Printf("[LOGGED MESSAGE] %s \n", message)
	return e.object.Send(message)
}

type RetryDecorator struct {
	object  Notifier
	Retries int
}

func (e *RetryDecorator) Send(message string) error {
	var err error
	for i := 0; i < e.Retries; i++ {
		err = e.object.Send(message)
		if err == nil {
			return nil
		}
		fmt.Printf("[RETRY %d failed]: %v\n", i+1, err)
	}
	return err
}
