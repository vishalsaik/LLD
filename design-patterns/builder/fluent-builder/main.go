package main

import (
	"errors"
	"fmt"
)

type Computer struct {
	CPU       string
	RAMGB     int
	StorageGB int
	GPU       string // optional — "" means integrated graphics, no discrete GPU
	OS        string
}

type ComputerBuilder struct {
	computer *Computer
}

func NewComputerBuilder() *ComputerBuilder {
	return &ComputerBuilder{computer: &Computer{}}
}

func (b *ComputerBuilder) SetCPU(s string) *ComputerBuilder {
	b.computer.CPU = s
	return b
}

func (b *ComputerBuilder) SetRAM(gb int) *ComputerBuilder     { b.computer.RAMGB = gb; return b }
func (b *ComputerBuilder) SetStorage(gb int) *ComputerBuilder { b.computer.StorageGB = gb; return b }
func (b *ComputerBuilder) SetGPU(gpu string) *ComputerBuilder { b.computer.GPU = gpu; return b }
func (b *ComputerBuilder) SetOS(os string) *ComputerBuilder   { b.computer.OS = os; return b }

func (b *ComputerBuilder) Build() (*Computer, error) {
	switch {
	case b.computer.CPU == "":
		return nil, errors.New("cannot build computer: CPU is required")
	case b.computer.RAMGB == 0:
		return nil, errors.New("cannot build computer: RAM is required")
	case b.computer.StorageGB == 0:
		return nil, errors.New("cannot build computer: storage is required")
	case b.computer.OS == "":
		return nil, errors.New("cannot build computer: OS is required")
	}
	return b.computer, nil
}

func main() {
	c, err := NewComputerBuilder().
		SetCPU("Ryzen 9").
		SetRAM(32).
		SetStorage(2000).
		SetGPU("RTX 4090").
		SetOS("Windows 11").
		Build()
	if err != nil {
		panic(err)
	}
	fmt.Printf("built: %+v\n", c)

	// Missing a required field (RAM) — Build() must reject this, not
	// silently hand back a half-built Computer.
	_, err = NewComputerBuilder().
		SetCPU("Ryzen 9").
		SetStorage(2000).
		SetOS("Windows 11").
		Build()
	fmt.Println("missing RAM ->", err)
}
