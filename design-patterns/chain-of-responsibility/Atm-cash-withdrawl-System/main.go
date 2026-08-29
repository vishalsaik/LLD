package main

import "fmt"

func main() {
	fiveHundred := &FiveHundredHandler{}
	twoHundred := &TwoHundredHandler{}
	hundred := &HundredHandler{}

	fiveHundred.SetNext(twoHundred).SetNext(hundred)

	requests := []withDrawlRequest{
		{Amount: 1300},
		{Amount: 900},
		{Amount: 100},
		{Amount: 50},
	}

	for _, req := range requests {
		fmt.Printf("\nWithdrawing ₹%d:\n", req.Amount)
		result := fiveHundred.Process(req)
		fmt.Println(result)
	}
}
