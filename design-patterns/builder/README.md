# Builder Pattern — Low Level Design in Go

Two ways to construct the same complex object in Go — **Fluent Builder** and **Builder + Director** — built to see exactly what problem each one solves that the previous one doesn't, instead of memorizing two unrelated-looking code shapes.

---

## What is a Builder?

Builder separates **constructing** a complex object from **representing** it — instead of one giant constructor call with a dozen positional arguments (some optional, some required, easy to mix up), you assemble the object step by step and only get the finished result at the end.

Go makes this more relevant than most languages: there's no constructor overloading and no named/optional parameters. A naive constructor for a 5-field object with 2 optional fields tempts you into:

```go
func NewComputer(cpu string, ramGB, storageGB int, gpu, os string) *Computer
```

Call it as `NewComputer("Ryzen 9", 32, 2000, "", "Windows")` and good luck remembering which blank string means "no GPU" six months later, or updating every call site the day a sixth field gets added.

---

## Folder Guide

| Folder | Demonstrates |
|--------|--------------|
| [`fluent-builder/`](./fluent-builder) | One builder, chained setter calls, validation at `Build()` |
| [`builder-with-director/`](./builder-with-director) | A `Builder` interface + `Director` that separates *the steps* from *the recipe* |

Both build the same product — a `Computer` with `CPU`, `RAMGB`, `StorageGB`, `GPU` (optional), and `OS`. Run either with `go run .` from inside its folder.

---

## Core Concepts

### 1. Fluent Builder — chaining instead of one long call

```go
type ComputerBuilder struct {
    computer *Computer
}

func (b *ComputerBuilder) SetCPU(s string) *ComputerBuilder { b.computer.CPU = s; return b }
func (b *ComputerBuilder) SetRAM(gb int) *ComputerBuilder   { b.computer.RAMGB = gb; return b }
// ...

func (b *ComputerBuilder) Build() (*Computer, error) {
    // validates every required field is set before returning
}
```

```go
c, err := NewComputerBuilder().
    SetCPU("Ryzen 9").
    SetRAM(32).
    SetStorage(2000).
    SetOS("Windows 11").
    Build()
```

The trick that makes chaining compile: **every setter returns `*ComputerBuilder`**, not `void`/nothing. Miss that on even one setter and the chain breaks at that call.

The other non-obvious piece: `Build()` must actually validate. A builder that just hands back whatever fields happen to be set — silently leaving `RAMGB` at its zero value if you forgot `SetRAM` — defeats the reason to have a `Build()` step at all. It should return a clear error for missing required fields, the same way a well-designed factory returns an error instead of a silent `nil`.

**What Fluent Builder doesn't solve**: nothing stops two different call sites from assembling wildly inconsistent machines by chaining different combinations of setters. There's no way to say "here is *the* recipe for a gaming PC" as a reusable, named thing — every call site re-derives its own combination by hand.

### 2. Builder + Director — separating the steps from the recipe

```go
type Builder interface {
    SetCPU()
    SetRAM()
    SetStorage()
    SetGPU()
    SetOS()
    Build() *Computer
}
```

Notice the steps take **no parameters**. That's deliberate — each concrete builder bakes in one fixed, internally-consistent set of values:

```go
type GamingComputerBuilder struct{ computer Computer }
func (b *GamingComputerBuilder) SetCPU() { b.computer.CPU = "High-end CPU" }
func (b *GamingComputerBuilder) SetGPU() { b.computer.GPU = "RTX 4090" }
// ...

type OfficeComputerBuilder struct{ computer Computer }
func (b *OfficeComputerBuilder) SetGPU() {} // no-op — office machines use integrated graphics
```

`Director` owns the one thing every recipe must get right — the **order** the steps run in — and nothing else:

```go
type Director struct{}

func (Director) Construct(b Builder) *Computer {
    b.SetCPU()
    b.SetRAM()
    b.SetStorage()
    b.SetGPU()
    b.SetOS()
    return b.Build()
}
```

```go
director := Director{}
gaming := director.Construct(&GamingComputerBuilder{})
office := director.Construct(&OfficeComputerBuilder{})
```

The important thing to notice: **`Director` never touches a `Computer` field directly.** It only calls methods, in a fixed sequence, on whichever `Builder` it's handed. The values live entirely inside the concrete builder; the order lives entirely inside `Director`. Neither one needs to know the other's details — that's the separation this variant buys you over Fluent Builder.

**What this solves that Fluent Builder didn't**: a named, reusable recipe (`GamingComputerBuilder`) that's guaranteed internally consistent every single time, instead of trusting every call site to chain the right setters with the right values. **The cost**: each concrete builder's steps aren't configurable per-call anymore — they're fixed per-recipe. That's a deliberate trade-off, not a limitation to work around.

### 3. `Construct(b Builder)`, not `Construct(b *Builder)`

A common slip: passing a *pointer to an interface* (`*Builder`) instead of the interface value itself. Interfaces in Go are already reference-like internally (they carry a type + a pointer/value pair) — wrapping one in another pointer almost never buys you anything and just adds a layer of indirection to dereference. `Construct(b Builder)` is the correct, idiomatic signature.

---

## Comparison

| Approach | Configurable per call? | Guarantees a consistent "recipe"? | Validation |
|---|:---:|:---:|---|
| Fluent Builder | ✅ — any combination of setters | ❌ — no named, reusable preset | `Build()` checks required fields |
| Builder + Director | ❌ — each concrete builder is one fixed recipe | ✅ — same builder type always produces the same shape of result | Each concrete builder can validate its own `Build()` |

**Use Fluent Builder** when callers genuinely need to customize each field per call site. **Use Builder + Director** when the same few configurations get built repeatedly and must stay internally consistent — e.g. "gaming preset" vs "office preset" — and you don't want that consistency to depend on every caller remembering the right combination of setters.

---

## Key Invariants Verified by These Examples

1. Every fluent setter returns `*ComputerBuilder` — chaining compiles and short-circuits correctly
2. `Build()` rejects a `Computer` missing any required field with a clear error, never a silent zero-valued result
3. `Director.Construct` runs the same five steps in the same order regardless of which concrete `Builder` it receives
4. `GamingComputerBuilder` and `OfficeComputerBuilder` each produce an internally consistent machine — no field accidentally left at its recipe-inappropriate default

---

## References
- [Builder Pattern — Refactoring Guru](https://refactoring.guru/design-patterns/builder)
- [Effective Go — Constructors](https://go.dev/doc/effective_go#composite_literals)
