// Package parkinglot ties every other package together: it's the Singleton
// orchestrator that gates, tickets, and everything upstream talk to.
package parkinglot

import (
	"fmt"
	"sync"
	"time"

	"lld/parking-lot-system/assignment"
	"lld/parking-lot-system/parkingfloor"
	"lld/parking-lot-system/payment"
	"lld/parking-lot-system/ticket"
	"lld/parking-lot-system/vehicle"
)

/*
★ Singleton Pattern ─────────────────────────────────────────────────────
A physical garage has exactly one authoritative view of "which spots are
free right now." If two ParkingLot instances existed, two entry gates
could each independently decide spot F1-C1 is free and hand it to two
different cars. sync.Once makes first-access initialization safe even if
two gates start up concurrently, without forcing construction to happen
in an init() before main() gets a chance to choose which strategies to
wire in. See design-patterns/singleton/sync-once for the pattern in
isolation, and DESIGN.md here for why it's the right fit for this role
specifically (shared mutable state that must never fork into two copies).
──────────────────────────────────────────────────────────────────────────
*/
type ParkingLot struct {
	Floors     []*parkingfloor.ParkingFloor
	tickets    map[string]*ticket.Ticket
	mu         sync.Mutex
	assignment assignment.SpotAssignmentStrategy
	fee        payment.FeeStrategy
}

var (
	instance *ParkingLot
	once     sync.Once
)

// GetParkingLot returns the single ParkingLot instance, constructing it on
// the first call. Only the first caller's floors/strategies take effect —
// later calls just return the already-built instance, same as any
// Singleton accessor. Every call (not just the first) goes through
// once.Do, so every caller's read of instance is synchronized against
// whichever goroutine actually ran the initializer — see logger-system's
// DESIGN.md/report for the bug that shows up when an accessor skips this.
func GetParkingLot(floors []*parkingfloor.ParkingFloor, assign assignment.SpotAssignmentStrategy, fee payment.FeeStrategy) *ParkingLot {
	once.Do(func() {
		instance = &ParkingLot{
			Floors:     floors,
			tickets:    make(map[string]*ticket.Ticket),
			assignment: assign,
			fee:        fee,
		}
	})
	return instance
}

// Park finds a spot via the configured SpotAssignmentStrategy, occupies it,
// and issues a ticket. Locked so two simultaneous entries can't race for
// the same spot between "find" and "assign".
func (p *ParkingLot) Park(v *vehicle.Vehicle) (*ticket.Ticket, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	floor, spot, err := p.assignment.FindSpot(p.Floors, v.Type)
	if err != nil {
		return nil, err
	}
	if err := floor.Park(spot, v); err != nil {
		return nil, err
	}

	t := ticket.NewTicket(v, floor, spot)
	p.tickets[t.ID] = t
	return t, nil
}

// Unpark closes out a ticket: frees the spot, computes the fee via the
// configured FeeStrategy, and returns the amount due.
func (p *ParkingLot) Unpark(ticketID string) (float64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	t, ok := p.tickets[ticketID]
	if !ok {
		return 0, fmt.Errorf("no such ticket: %s", ticketID)
	}

	t.Floor.Vacate(t.Spot)
	duration := time.Since(t.IssuedAt)
	amount := p.fee.Calculate(t.Vehicle.Type, duration)
	delete(p.tickets, ticketID)
	return amount, nil
}
