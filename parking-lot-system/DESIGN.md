# Parking Lot System — Design Document

## Goal

Design a multi-floor parking lot that can:
- Park a vehicle (motorcycle, car, or truck) in a spot sized for it
- Issue a ticket at entry and compute a fee at exit based on how long the
  vehicle stayed
- Let entry signage / a dashboard show live free-spot counts per floor
- Support swapping pricing rules or spot-picking policy without touching
  the core parking/unparking logic

This is one of the most common LLD interview prompts precisely because it
naturally wants *several* patterns working together rather than one in
isolation — unlike the single-pattern folders elsewhere in this repo
(`strategy/`, `factory/`, ...), this is closer to what an actual interview
whiteboard session produces.

---

## Patterns used, and why each one earns its place

### Singleton — `ParkingLot`
A physical garage has exactly one authoritative view of which spots are
free. If two `ParkingLot` instances existed, two entry gates could each
believe spot `F1-C1` is free and hand it to two different cars. `sync.Once`
gives thread-safe lazy initialization — see `design-patterns/singleton/sync-once`
for the pattern in isolation.

### Factory Method — `VehicleFactory`
Turning `(plate, type)` into a valid `Vehicle` is a small piece of
construction logic that every call site (entry gate, tests, admin tools)
would otherwise duplicate. Centralizing it means adding a new vehicle type
later touches one place, not every caller. This is the lightweight Factory
Method flavor, not Abstract Factory — there's one product shape (`Vehicle`),
not families of related objects that need to vary together.

### Strategy — `SpotAssignmentStrategy` and `FeeStrategy`
Two independent axes of "policy" in this system: *which spot* a vehicle
gets, and *how much* it's charged. Both change reasons and change rates
that have nothing to do with each other and nothing to do with the core
park/unpark flow, so each gets its own interface:
- `SpotAssignmentStrategy.FindSpot(...)` — nearest-first vs. best-fit vs.
  load-balanced across floors
- `FeeStrategy.Calculate(...)` — hourly vs. flat-day vs. peak-hour pricing

`ParkingLot` only ever calls one method on each interface. Open/Closed:
a new pricing scheme is a new type, not an edit to `ParkingLot`.

### Observer — `FloorObserver` / `DisplayBoard`
Entrance signage, a mobile app, and an ops dashboard all want to know when
a floor's occupancy changes, but `ParkingFloor` shouldn't need to know how
many kinds of display exist or how each one renders. `ParkingFloor` is the
subject; it just calls `Notify()` on whoever subscribed.

### Deliberately *not* used: State pattern
A spot only has two states — free or occupied — with no state-specific
*behavior* beyond that flag (no "spot is reserved and will auto-release
in 10 minutes" logic, etc.). A formal State pattern would add a type
hierarchy for two booleans' worth of behavior. `Occupied bool` on
`ParkingSpot` is the honest representation of that; introducing State here
would be pattern-for-pattern's-sake, which is worth calling out explicitly
since it's a common over-application in this exact problem.

---

## Folder Plan / File Structure

Each concept is its own Go package, not just a file — `parkinglot` imports
`vehicle`, `parkingfloor`, `ticket`, `assignment`, and `payment`; nothing
imports back the other way, so there's no cycle to reason about:

```
parking-lot-system/
├── DESIGN.md                    ← this file
├── README.md
├── main.go                      — package main; wires everything, demo entry point
├── vehicle/vehicle.go           — VehicleType, Vehicle, VehicleFactory
├── parkingspot/parkingspot.go   — SpotType, ParkingSpot
├── observer/observer.go         — FloorObserver, DisplayBoard
├── parkingfloor/parkingfloor.go — ParkingFloor (Observer subject)
├── ticket/ticket.go             — Ticket
├── assignment/assignment.go     — SpotAssignmentStrategy, NearestFirstAssignment
├── payment/payment.go           — FeeStrategy, HourlyFeeStrategy (+ a second
│                                   strategy left as an exercise, see below)
└── parkinglot/
    ├── parkinglot.go            — ParkingLot (Singleton, orchestrates everything)
    └── parkinglot_test.go       — concurrency test (-race)
```

Every identifier keeps its original name across the split (`vehicle.VehicleType`,
not `vehicle.Type`) — deliberately, so this file, `README.md`, both diagrams,
and both PDF reports stay accurate without a separate rename+regenerate pass.
It does mean `ParkingSpot.Assign`/`.Vacate` had to become exported (capital
`A`/`V`) since `parkingfloor` — the only caller that should use them — is now
a different package than `parkingspot`; within one package that pair stayed
unexported precisely so the compiler enforced "only ParkingFloor mutates
occupancy." Splitting into packages trades that compiler-enforced guarantee
for doc-comment discipline instead, which is worth knowing as a real cost of
this kind of refactor, not just a mechanical rename.

---

## Open exercise: second `FeeStrategy`

`payment/payment.go` ships with `HourlyFeeStrategy` fully implemented as the
reference example. A `TODO` block in that file sketches two genuinely
different pricing policies to implement next (flat day-rate vs. peak-hour
multiplier) along with their trade-offs — this is where garage-specific
business judgment actually lives, so it's worth writing by hand rather than
having it handed over.
