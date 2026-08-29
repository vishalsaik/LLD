# Parking Lot System — Low Level Design in Go

A multi-floor parking lot: park a vehicle in a spot sized for it, get a
ticket, and pay a fee on exit based on how long you stayed — while entrance
signage stays live-updated on free-spot counts. The classic LLD interview
prompt, and a good one because it naturally wants several patterns working
together instead of one in isolation.

Run it:

```
go run .
```

---

## Patterns, in one line each

| Pattern | Where | Why |
|---|---|---|
| Singleton | `ParkingLot` | Exactly one authoritative view of spot occupancy must exist |
| Factory Method | `VehicleFactory` | Centralizes vehicle construction so adding a type touches one place |
| Strategy | `SpotAssignmentStrategy`, `FeeStrategy` | Spot-picking policy and pricing policy each vary independently of the core flow |
| Observer | `FloorObserver` / `DisplayBoard` | Any number of displays react to occupancy changes without `ParkingFloor` knowing about them |

Full rationale for each — including why **State** was deliberately left
out — is in [DESIGN.md](DESIGN.md).

---

## Flow

```
VehicleFactory.CreateVehicle(plate, type)
        │
        ▼
ParkingLot.Park(vehicle)
        │
        ├─► SpotAssignmentStrategy.FindSpot(floors, type)  → (floor, spot)
        ├─► floor.Park(spot, vehicle)                      → notifies observers
        └─► NewTicket(vehicle, floor, spot)

...time passes...

ParkingLot.Unpark(ticketID)
        │
        ├─► floor.Vacate(spot)                              → notifies observers
        └─► FeeStrategy.Calculate(vehicle.Type, duration)   → amount due
```

`ParkingLot` never branches on *which* spot-picking policy or *which*
pricing rule is active — it only calls the two interface methods above.
Swapping either is a one-line change where `GetParkingLot(...)` is called
in `main.go`.

---

## Packages

One concept per package — `parkinglot` is the only one that imports
everything else; nothing imports it back.

```
vehicle/vehicle.go             — VehicleType, Vehicle, VehicleFactory
parkingspot/parkingspot.go     — SpotType (+ CanFit sizing rule), ParkingSpot
observer/observer.go           — FloorObserver interface, DisplayBoard
parkingfloor/parkingfloor.go   — ParkingFloor (Observer subject)
ticket/ticket.go                — Ticket
assignment/assignment.go        — SpotAssignmentStrategy, NearestFirstAssignment
payment/payment.go               — FeeStrategy, HourlyFeeStrategy (+ exercise, see below)
parkinglot/parkinglot.go          — ParkingLot (Singleton)
parkinglot/parkinglot_test.go      — concurrency test (-race)
main.go                             — demo entry point
```

---

## Open exercise

`payment/payment.go` has `HourlyFeeStrategy` fully implemented as the
reference. A second `FeeStrategy` — `FlatDayRateStrategy` or
`PeakHourFeeStrategy` — is sketched as a `TODO` in that file with the
trade-offs of each, left unimplemented on purpose: pricing policy is where
actual garage-specific business judgment lives, so it's worth writing by
hand rather than handed over.
