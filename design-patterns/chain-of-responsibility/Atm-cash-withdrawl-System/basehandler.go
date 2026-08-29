package main

type BaseHandler struct {
	next withDrawlHandler
}

func (b *BaseHandler) SetNext(next withDrawlHandler) withDrawlHandler {
	b.next = next
	return next
}
func (b *BaseHandler) Next(request withDrawlRequest) string {
	if b.next != nil {
		return b.next.Process(request)
	}
	// chain exhausted — was everything dispensed?
	if request.Amount == 0 {
		return "Dispensed successfully"
	}
	return "Cannot dispense remaining amount"
}
