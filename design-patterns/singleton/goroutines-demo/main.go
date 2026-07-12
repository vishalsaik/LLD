package main

import (
	"fmt"
	"sync"
)

// ── Naive singleton (unsafe) ─────────────────────────────────────────────────

type NaiveDB struct{ Host string }

var naiveDB *NaiveDB

func GetNaiveDB() *NaiveDB {
	if naiveDB == nil {
		naiveDB = &NaiveDB{Host: "localhost"}
	}
	return naiveDB
}

// ── Safe singleton (sync.Once) ───────────────────────────────────────────────

type SafeDB struct{ Host string }

var (
	safeDB *SafeDB
	once   sync.Once
)

func GetSafeDB() *SafeDB {
	once.Do(func() { safeDB = &SafeDB{Host: "localhost"} })
	return safeDB
}

// ── Goroutine stress tests ───────────────────────────────────────────────────

// naiveRaceDemo spawns n goroutines all calling GetNaiveDB concurrently.
// Run with: go run -race main.go  to see the race detector fire.
func naiveRaceDemo(n int) {
	results := make([]*NaiveDB, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = GetNaiveDB()
		}(i)
	}

	wg.Wait()

	allSame := true
	for _, r := range results {
		if r != results[0] {
			allSame = false
			break
		}
	}
	fmt.Printf("[naive]  %d goroutines → all same instance? %v  (run -race to detect issue)\n", n, allSame)
}

// safeDemo spawns n goroutines all calling GetSafeDB concurrently.
// All goroutines must get the exact same pointer.
func safeDemo(n int) {
	results := make([]*SafeDB, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = GetSafeDB()
		}(i)
	}

	wg.Wait()

	allSame := true
	for _, r := range results {
		if r != results[0] {
			allSame = false
			break
		}
	}
	fmt.Printf("[once]   %d goroutines → all same instance? %v\n", n, allSame)
}

func main() {
	naiveRaceDemo(100)
	safeDemo(100)
}
