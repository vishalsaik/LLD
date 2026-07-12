package main

import (
	"fmt"
	"sync"
)

// ConfigManager — singleton using sync.Once (idiomatic Go).
type ConfigManager struct {
	DBHost string
	DBPort int
	AppEnv string
}

var (
	instance *ConfigManager
	once     sync.Once
)

// GetInstance returns the single ConfigManager.
// TODO: use once.Do to initialize `instance` exactly once.
// Hint: once.Do(func() { instance = &ConfigManager{DBHost: "localhost", DBPort: 5432, AppEnv: "dev"} })
func GetInstance() *ConfigManager {
	once.Do(func() {
		instance = &ConfigManager{
			DBHost: "localhost",
			DBPort: 5433,
			AppEnv: "Dev",
		}
	})
	return instance
}

func main() {
	c1 := GetInstance()
	c2 := GetInstance()

	fmt.Println("Same pointer?", c1 == c2) // must be true

	c1.DBHost = "localhost"
	fmt.Println("DBHost via c2:", c2.DBHost) // must match — same struct in memory
}
