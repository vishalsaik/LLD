package main

import "fmt"

func main() {
	kinds := []string{"car", "bike", "truck", "bus"}
	for _, kind := range kinds {
		v, err := NewVehicle(kind)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		v.Rent()
	}
}
