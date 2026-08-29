package main

import (
	"fmt"
	"strings"
)

func NewVehicle(kind string) (Vehicle, error) {
	switch strings.ToLower(kind) {
	case "car":
		return newCar(), nil
	case "bike":
		return newBike(), nil
	case "truck":
		return newTruck(), nil
	}
	return nil, fmt.Errorf("unknown vehicle type: %s", kind)
}
