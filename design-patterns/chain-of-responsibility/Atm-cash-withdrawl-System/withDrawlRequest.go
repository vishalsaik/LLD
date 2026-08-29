package main

type withDrawlRequest struct {
	Amount int
}
type withDrawlHandler interface {
	SetNext(next withDrawlHandler) withDrawlHandler
	Process(req withDrawlRequest) string
}
