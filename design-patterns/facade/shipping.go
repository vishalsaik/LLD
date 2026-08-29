package main

import "fmt"

type Shipping struct{}

func (s *Shipping) ArrangeShipping(item string) string {
	tracking := "TRACK-" + item
	fmt.Printf("shipping: arranged for %q, tracking %s\n", item, tracking)
	return tracking
}
