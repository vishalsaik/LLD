// Package parkingspot models a single parking bay: its size category and
// its current occupancy.
package parkingspot

import (
	"fmt"

	"lld/parking-lot-system/vehicle"
)

// SpotType is the size category a parking spot supports.
type SpotType int

const (
	SpotMotorcycle SpotType = iota
	SpotCompact
	SpotLarge
)

func (s SpotType) String() string {
	switch s {
	case SpotMotorcycle:
		return "Motorcycle"
	case SpotCompact:
		return "Compact"
	case SpotLarge:
		return "Large"
	default:
		return "Unknown"
	}
}

// CanFit reports whether a vehicle of the given type may use a spot of this
// size: a motorcycle fits anywhere, a car needs Compact or Large, a truck
// needs Large only. Mirrors how real garages size their bays.
func (s SpotType) CanFit(v vehicle.VehicleType) bool {
	switch v {
	case vehicle.Motorcycle:
		return true
	case vehicle.Car:
		return s == SpotCompact || s == SpotLarge
	case vehicle.Truck:
		return s == SpotLarge
	default:
		return false
	}
}

// ParkingSpot is a single bay on a floor.
//
// Occupied models spot state directly with a bool + a Vehicle pointer,
// rather than through a full State-pattern hierarchy — see DESIGN.md for
// why a formal State pattern would be over-engineering here (two states,
// no state-specific behavior beyond the flag).
type ParkingSpot struct {
	ID       string
	Type     SpotType
	Occupied bool
	Vehicle  *vehicle.Vehicle
}

func NewParkingSpot(id string, t SpotType) *ParkingSpot {
	return &ParkingSpot{ID: id, Type: t}
}

// Assign and Vacate are exported so package parkingfloor — the only caller
// that should ever use them — can reach them across the package boundary.
// Within a single package this pair would stay unexported so the compiler
// itself enforced "only ParkingFloor mutates occupancy"; splitting into
// packages trades that compiler-enforced guarantee for doc-comment
// discipline instead. Call these through ParkingFloor.Park/Vacate, not
// directly.
func (s *ParkingSpot) Assign(v *vehicle.Vehicle) error {
	if s.Occupied {
		return fmt.Errorf("spot %s is already occupied", s.ID)
	}
	s.Occupied = true
	s.Vehicle = v
	return nil
}

func (s *ParkingSpot) Vacate() {
	s.Occupied = false
	s.Vehicle = nil
}
