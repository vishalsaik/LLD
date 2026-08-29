package main

import (
	"fmt"

	"lld/parking-lot-system/assignment"
	"lld/parking-lot-system/observer"
	"lld/parking-lot-system/parkingfloor"
	"lld/parking-lot-system/parkinglot"
	"lld/parking-lot-system/parkingspot"
	"lld/parking-lot-system/payment"
	"lld/parking-lot-system/vehicle"
)

func main() {
	factory := vehicle.NewVehicleFactory()

	floor1 := parkingfloor.NewParkingFloor("F1", []*parkingspot.ParkingSpot{
		parkingspot.NewParkingSpot("F1-M1", parkingspot.SpotMotorcycle),
		parkingspot.NewParkingSpot("F1-C1", parkingspot.SpotCompact),
		parkingspot.NewParkingSpot("F1-C2", parkingspot.SpotCompact),
		parkingspot.NewParkingSpot("F1-L1", parkingspot.SpotLarge),
	})
	floor1.Subscribe(observer.NewDisplayBoard("Entrance Sign"))

	lot := parkinglot.GetParkingLot(
		[]*parkingfloor.ParkingFloor{floor1},
		assignment.NearestFirstAssignment{},
		payment.NewHourlyFeeStrategy(),
	)

	car := factory.CreateVehicle("KA-01-HH-1234", vehicle.Car)
	ticket, err := lot.Park(car)
	if err != nil {
		fmt.Println("park error:", err)
		return
	}
	fmt.Printf("Parked %s at spot %s (floor %s), ticket %s\n",
		car.LicensePlate, ticket.Spot.ID, ticket.Floor.ID, ticket.ID)

	amount, err := lot.Unpark(ticket.ID)
	if err != nil {
		fmt.Println("unpark error:", err)
		return
	}
	fmt.Printf("Vehicle %s exited. Amount due: $%.2f\n", car.LicensePlate, amount)
}
