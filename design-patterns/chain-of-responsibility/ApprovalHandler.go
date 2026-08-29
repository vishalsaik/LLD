package main

type ApprovalHandler interface {
	SetNext(next ApprovalHandler) ApprovalHandler
	Approve(amount float64) string
}
