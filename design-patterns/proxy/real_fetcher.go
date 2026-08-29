package main

import "fmt"

type RealFetcher struct {
}

func (r *RealFetcher) Fetch(query string) string {
	fmt.Printf("hitting the real (slow) data source for %q...\n", query)
	return fmt.Sprintf("result for %q", query)
}
