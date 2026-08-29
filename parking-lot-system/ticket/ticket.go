// Package ticket models the receipt issued at entry and redeemed at exit.
package ticket

import (
	"fmt"
	"time"

	"lld/parking-lot-system/parkingfloor"
	"lld/parking-lot-system/parkingspot"
	"lld/parking-lot-system/vehicle"
)

// Ticket ties a vehicle to the exact spot/floor it occupies and the time it
// arrived, so exit can compute a duration and free the right spot without
// searching every floor for it.
type Ticket struct {
	ID       string
	Vehicle  *vehicle.Vehicle
	Floor    *parkingfloor.ParkingFloor
	Spot     *parkingspot.ParkingSpot
	IssuedAt time.Time
}

func NewTicket(v *vehicle.Vehicle, floor *parkingfloor.ParkingFloor, spot *parkingspot.ParkingSpot) *Ticket {
	return &Ticket{
		ID:       fmt.Sprintf("%s-%s-%d", floor.ID, spot.ID, time.Now().UnixNano()),
		Vehicle:  v,
		Floor:    floor,
		Spot:     spot,
		IssuedAt: time.Now(),
	}
}
