// Package assignment holds the spot-picking policy: given the garage's
// floors and a vehicle type, decide which spot it gets.
package assignment

import (
	"fmt"

	"lld/parking-lot-system/parkingfloor"
	"lld/parking-lot-system/parkingspot"
	"lld/parking-lot-system/vehicle"
)

/*
★ Strategy Pattern (spot selection) ────────────────────────────────────
Different garages want different allocation policies — nearest-to-entrance
for customer convenience, or pack-tightly-first so an empty wing can be
closed overnight to save lighting/heating. SpotAssignmentStrategy extracts
"how to pick a spot" behind one interface so ParkingLot never branches on
policy: swapping strategies is a one-line change at construction time, and
each policy is independently unit-testable without a whole ParkingLot.
────────────────────────────────────────────────────────────────────────
*/
type SpotAssignmentStrategy interface {
	FindSpot(floors []*parkingfloor.ParkingFloor, vType vehicle.VehicleType) (*parkingfloor.ParkingFloor, *parkingspot.ParkingSpot, error)
}

// NearestFirstAssignment scans floors in order (floor 0 = closest to the
// entrance) and returns the first free spot that fits the vehicle. Simple
// and predictable for drivers, at the cost of not load-balancing occupancy
// evenly across floors.
type NearestFirstAssignment struct{}

func (NearestFirstAssignment) FindSpot(floors []*parkingfloor.ParkingFloor, vType vehicle.VehicleType) (*parkingfloor.ParkingFloor, *parkingspot.ParkingSpot, error) {
	for _, floor := range floors {
		for _, spot := range floor.Spots {
			if !spot.Occupied && spot.Type.CanFit(vType) {
				return floor, spot, nil
			}
		}
	}
	return nil, nil, fmt.Errorf("no available spot for vehicle type %s", vType)
}
