package main

import "fmt"

func main() {
	facade := NewMovieFacade()
	err := facade.BookTicket("paradise", "51", "night", "vishal", 120)
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = facade.BookTicket("liger", "A05", "night", "vishal", 120)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
