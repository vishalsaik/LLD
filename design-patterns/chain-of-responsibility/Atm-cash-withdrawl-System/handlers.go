package main

import "fmt"

type FiveHundredHandler struct {
	BaseHandler
}
type TwoHundredHandler struct {
	BaseHandler
}
type HundredHandler struct {
	BaseHandler
}

func (f *FiveHundredHandler) Process(req withDrawlRequest) string {
	var notes int
	notes = req.Amount / 500
	remaining := req.Amount % 500
	if notes > 0 { // only print if actually dispensing
		fmt.Printf("₹500 × %d notes\n", notes)
	}
	req.Amount = remaining
	return f.Next(req)
}

func (f *TwoHundredHandler) Process(req withDrawlRequest) string {
	var notes int
	notes = req.Amount / 200
	remaining := req.Amount % 200
	if notes > 0 { // only print if actually dispensing
		fmt.Printf("₹200 × %d notes\n", notes)
	}
	req.Amount = remaining
	return f.Next(req)
}

func (f *HundredHandler) Process(req withDrawlRequest) string {
	var notes int
	notes = req.Amount / 100
	remaining := req.Amount % 100
	if notes > 0 { // only print if actually dispensing
		fmt.Printf("₹100 × %d notes\n", notes)
	}
	req.Amount = remaining
	return f.Next(req)
}
