package main

import "fmt"

type WalkingStrategy struct {
}

func (w *WalkingStrategy) BuildRoute(from, to string) {
	fmt.Printf("travelling from %s to %s via walking \n", from, to)
}

type CyclingStrategy struct {
}

func (w *CyclingStrategy) BuildRoute(from, to string) {
	fmt.Printf("travelling from %s to %s via cycling \n", from, to)
}

type DrivingStrategy struct {
}

func (w *DrivingStrategy) BuildRoute(from, to string) {
	fmt.Printf("travelling from %s to %s via driving \n", from, to)
}
