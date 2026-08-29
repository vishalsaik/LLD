// Package payment holds the fee-calculation policy: given a vehicle type
// and how long it parked, decide what it owes.
package payment

import (
	"time"

	"lld/parking-lot-system/vehicle"
)

/*
★ Strategy Pattern (fee calculation) ───────────────────────────────────
Pricing rules change far more often than the rest of a parking system — a
garage might switch from flat hourly billing to a first-hour-free promo,
or add weekend pricing, without touching ticketing, spot allocation, or
gates at all. FeeStrategy isolates "how much to charge" behind one
interface so ParkingLot only ever calls Calculate() and never encodes a
pricing rule itself (Open/Closed: a new pricing scheme is a new type, zero
edits to ParkingLot).
──────────────────────────────────────────────────────────────────────────
*/
type FeeStrategy interface {
	Calculate(vType vehicle.VehicleType, duration time.Duration) float64
}

// HourlyFeeStrategy charges a flat per-hour rate per vehicle type, rounding
// any partial hour up to a full hour and enforcing a one-hour minimum —
// matches how most real garages bill.
type HourlyFeeStrategy struct {
	RatePerHour map[vehicle.VehicleType]float64
}

func NewHourlyFeeStrategy() *HourlyFeeStrategy {
	return &HourlyFeeStrategy{
		RatePerHour: map[vehicle.VehicleType]float64{
			vehicle.Motorcycle: 10,
			vehicle.Car:        20,
			vehicle.Truck:      30,
		},
	}
}

func (h *HourlyFeeStrategy) Calculate(vType vehicle.VehicleType, duration time.Duration) float64 {
	billableHours := int(duration.Hours())
	if duration.Hours() > float64(billableHours) {
		billableHours++ // round any partial hour up
	}
	if billableHours < 1 {
		billableHours = 1 // one-hour minimum charge
	}
	return float64(billableHours) * h.RatePerHour[vType]
}

// TODO(you): implement a second FeeStrategy here.
//
// Two ideas with genuinely different trade-offs — pick whichever interests
// you more, both are realistic garage pricing policies:
//
//  1. FlatDayRateStrategy — one fixed price once duration crosses some
//     threshold (e.g. anything over 8 hours costs the same flat $40,
//     capping what a full-day parker pays). Simpler for the customer to
//     reason about, but the garage loses revenue from anyone who would
//     have paid more under pure hourly billing.
//
//  2. PeakHourFeeStrategy — applies a rate multiplier (e.g. 1.5x) if the
//     ticket was issued inside a configurable peak window (say 8-10am or
//     5-7pm). Captures more revenue exactly when demand for spots is
//     highest, but needs the ticket's issue time and a window-overlap
//     check, and is harder for a customer to predict before they park.
//
// Either one just needs to satisfy the FeeStrategy interface above (one
// method, `Calculate(vType vehicle.VehicleType, duration time.Duration) float64`)
// — ParkingLot won't need any changes to accept it. Wire it in by passing
// it as the third argument to GetParkingLot(...) in main.go in place of
// NewHourlyFeeStrategy().
