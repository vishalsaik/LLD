package main

import "fmt"

// NaiveDB — singleton WITHOUT thread safety.
// Anti-pattern: shown here to understand WHY sync.Once is needed.
// If two goroutines both see naiveDB == nil at the same time,
// both create a new instance — you get two "singletons".
type NaiveDB struct {
	Host string
	Port int
}

var naiveDB *NaiveDB

func GetNaiveDB() *NaiveDB {
	if naiveDB == nil { // ← two goroutines can both pass this simultaneously
		naiveDB = &NaiveDB{Host: "localhost", Port: 5432}
	}
	return naiveDB
}

func main() {
	a := GetNaiveDB()
	b := GetNaiveDB()

	fmt.Println("Same pointer?", a == b) // true in single-goroutine world...
	fmt.Println("Run goroutines-demo to see this break under concurrency.")
}
