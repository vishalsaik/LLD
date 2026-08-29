// Package parkingfloor groups spots into a floor and is the Observer
// Subject: it owns the list of subscribed observers and notifies them
// whenever occupancy changes, so callers never have to remember to update
// displays themselves after every park/unpark.
package parkingfloor

import (
	"lld/parking-lot-system/observer"
	"lld/parking-lot-system/parkingspot"
	"lld/parking-lot-system/vehicle"
)

type ParkingFloor struct {
	ID        string
	Spots     []*parkingspot.ParkingSpot
	observers []observer.FloorObserver
}

func NewParkingFloor(id string, spots []*parkingspot.ParkingSpot) *ParkingFloor {
	return &ParkingFloor{ID: id, Spots: spots}
}

func (f *ParkingFloor) Subscribe(o observer.FloorObserver) {
	f.observers = append(f.observers, o)
}

func (f *ParkingFloor) FreeSpotCount() int {
	count := 0
	for _, s := range f.Spots {
		if !s.Occupied {
			count++
		}
	}
	return count
}

// Park occupies spot with vehicle and notifies observers of the resulting
// free-spot count. Occupancy changes always flow through the floor (never
// ParkingSpot directly) so notification can never be forgotten.
func (f *ParkingFloor) Park(spot *parkingspot.ParkingSpot, v *vehicle.Vehicle) error {
	if err := spot.Assign(v); err != nil {
		return err
	}
	f.notifyObservers()
	return nil
}

func (f *ParkingFloor) Vacate(spot *parkingspot.ParkingSpot) {
	spot.Vacate()
	f.notifyObservers()
}

func (f *ParkingFloor) notifyObservers() {
	free := f.FreeSpotCount()
	for _, o := range f.observers {
		o.Notify(f.ID, free)
	}
}
