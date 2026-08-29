package main

type BaseHandler struct {
	next ApprovalHandler
}

func (b *BaseHandler) SetNext(next ApprovalHandler) ApprovalHandler {
	b.next = next
	return next
}

func (b *BaseHandler) Next(amount float64) string {
	if b.next != nil {
		return b.next.Approve(amount)
	}
	return "no approver available for this amount"
}
