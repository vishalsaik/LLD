package main

import "fmt"

type Computer struct {
	CPU       string
	RAMGB     int
	StorageGB int
	GPU       string // optional — "" means integrated graphics, no discrete GPU
	OS        string
}

// Builder is the set of steps every "recipe" must implement. Note none of
// the steps take parameters — each concrete Builder bakes in one fixed,
// internally-consistent set of values. That's what makes it a reusable
// named recipe instead of a per-call configuration.
type Builder interface {
	SetCPU()
	SetRAM()
	SetStorage()
	SetGPU()
	SetOS()
	Build() *Computer
}

type GamingComputerBuilder struct{ computer Computer }

func (b *GamingComputerBuilder) SetCPU()     { b.computer.CPU = "High-end CPU" }
func (b *GamingComputerBuilder) SetRAM()     { b.computer.RAMGB = 32 }
func (b *GamingComputerBuilder) SetStorage() { b.computer.StorageGB = 2000 }
func (b *GamingComputerBuilder) SetGPU()     { b.computer.GPU = "RTX 4090" }
func (b *GamingComputerBuilder) SetOS()      { b.computer.OS = "Windows 11" }
func (b *GamingComputerBuilder) Build() *Computer {
	return &b.computer
}

type OfficeComputerBuilder struct{ computer Computer }

func (b *OfficeComputerBuilder) SetCPU()     { b.computer.CPU = "Mid-range CPU" }
func (b *OfficeComputerBuilder) SetRAM()     { b.computer.RAMGB = 16 }
func (b *OfficeComputerBuilder) SetStorage() { b.computer.StorageGB = 512 }
func (b *OfficeComputerBuilder) SetGPU()     {} // no-op: office machines use integrated graphics
func (b *OfficeComputerBuilder) SetOS()      { b.computer.OS = "Windows 11" }
func (b *OfficeComputerBuilder) Build() *Computer {
	return &b.computer
}

// Director owns the one thing every recipe must get right: the order the
// steps run in. Concrete builders never call their own steps — only the
// Director does, so the order lives in exactly one place.
type Director struct{}

func (Director) Construct(b Builder) *Computer {
	b.SetCPU()
	b.SetRAM()
	b.SetStorage()
	b.SetGPU()
	b.SetOS()
	return b.Build()
}

func main() {
	director := Director{}

	gaming := director.Construct(&GamingComputerBuilder{})
	fmt.Printf("gaming: %+v\n", gaming)

	office := director.Construct(&OfficeComputerBuilder{})
	fmt.Printf("office: %+v\n", office)
}
