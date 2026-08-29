// Package observer defines the notification seam between ParkingFloor and
// anything that wants to know about occupancy changes. Deliberately has no
// dependency on any other package here — an observer only ever sees a
// floor ID and a count, never the floor itself.
package observer

import "fmt"

/*
★ Observer Pattern ─────────────────────────────────────────────────────
FloorObserver lets any number of displays (entrance signage, a mobile app,
an ops dashboard) react to a floor's occupancy changing, without
ParkingFloor knowing anything about *what* a display is or how it renders.
ParkingFloor (the Subject) only ever calls Notify() on whoever is
registered — adding a new kind of display later means writing a new
observer, not editing ParkingFloor.
────────────────────────────────────────────────────────────────────────
*/
type FloorObserver interface {
	Notify(floorID string, freeSpots int)
}

// DisplayBoard is a concrete observer standing in for a physical sign at
// the garage entrance (or a dashboard widget, or a push notification —
// same interface either way).
type DisplayBoard struct {
	Name string
}

func NewDisplayBoard(name string) *DisplayBoard {
	return &DisplayBoard{Name: name}
}

func (d *DisplayBoard) Notify(floorID string, freeSpots int) {
	fmt.Printf("[%s] Floor %s: %d spot(s) free\n", d.Name, floorID, freeSpots)
}
