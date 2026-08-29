package parkinglot

import (
	"fmt"
	"sync"
	"testing"

	"lld/parking-lot-system/assignment"
	"lld/parking-lot-system/parkingfloor"
	"lld/parking-lot-system/parkingspot"
	"lld/parking-lot-system/payment"
	"lld/parking-lot-system/vehicle"
)

// TestConcurrentParkNoDoubleBooking fires more simultaneous Park() calls
// than there are spots and checks two things the mu Mutex in ParkingLot
// exists to guarantee: exactly one goroutine wins each spot (no double
// booking), and every loser gets a clean error instead of a panic or a
// silently corrupted tickets map. Run with -race to confirm there's no
// unsynchronized access underneath the reported result.
func TestConcurrentParkNoDoubleBooking(t *testing.T) {
	spots := []*parkingspot.ParkingSpot{
		parkingspot.NewParkingSpot("T-C1", parkingspot.SpotCompact),
		parkingspot.NewParkingSpot("T-C2", parkingspot.SpotCompact),
		parkingspot.NewParkingSpot("T-C3", parkingspot.SpotCompact),
	}
	floor := parkingfloor.NewParkingFloor("T1", spots)
	lot := GetParkingLot([]*parkingfloor.ParkingFloor{floor}, assignment.NearestFirstAssignment{}, payment.NewHourlyFeeStrategy())

	const attempts = 20
	factory := vehicle.NewVehicleFactory()
	results := make(chan error, attempts)
	var wg sync.WaitGroup

	for i := range attempts {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			v := factory.CreateVehicle(fmt.Sprintf("PLATE-%d", i), vehicle.Car)
			_, err := lot.Park(v)
			results <- err
		}(i)
	}
	wg.Wait()
	close(results)

	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		}
	}

	if succeeded != len(spots) {
		t.Fatalf("expected exactly %d successful parks (one per spot), got %d", len(spots), succeeded)
	}
	if got := len(lot.tickets); got != len(spots) {
		t.Fatalf("expected %d tickets recorded, got %d", len(spots), got)
	}
}
