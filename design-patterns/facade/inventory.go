package main

import "fmt"

type Inventory struct{}

func (i *Inventory) CheckStock(item string) bool {
	fmt.Printf("inventory: checking stock for %q\n", item)
	return item != "out-of-stock-item"
}
