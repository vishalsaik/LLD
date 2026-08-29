// Package vehicle models the vehicles that can be parked and how they're
// constructed. It has no dependency on any other package in this system —
// every other package depends on it, never the other way around.
package vehicle

// VehicleType identifies the category of vehicle entering the lot.
// A distinct enum type (rather than a raw string) lets the compiler catch
// typos like "Cr" instead of "Car" at compile time.
type VehicleType int

const (
	Motorcycle VehicleType = iota
	Car
	Truck
)

func (v VehicleType) String() string {
	switch v {
	case Motorcycle:
		return "Motorcycle"
	case Car:
		return "Car"
	case Truck:
		return "Truck"
	default:
		return "Unknown"
	}
}

// Vehicle represents any vehicle that can be parked.
type Vehicle struct {
	LicensePlate string
	Type         VehicleType
}

/*
★ Factory Method Pattern ──────────────────────────────────────────────
Factory centralizes the *rules* for turning a plate + type into a valid
Vehicle. Without it, every caller (entry gate, tests, admin tools) would
duplicate construction logic, and adding a new vehicle type later means
touching one place instead of every call site.

This is the lightweight Factory Method flavor rather than Abstract
Factory: there's one product shape (Vehicle) with a type field, not
families of related objects (like Factory's abstract-factory/ folder,
where Windows/Mac each need a whole matching set of UI components).
────────────────────────────────────────────────────────────────────────
*/
type VehicleFactory struct{}

func NewVehicleFactory() *VehicleFactory {
	return &VehicleFactory{}
}

func (f *VehicleFactory) CreateVehicle(plate string, vType VehicleType) *Vehicle {
	return &Vehicle{LicensePlate: plate, Type: vType}
}
