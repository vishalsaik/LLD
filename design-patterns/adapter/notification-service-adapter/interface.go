package main

type MessageSender interface {
	Send(to, message string) error
}
