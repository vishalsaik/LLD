# Builder Pattern — Design Document

## Goal
Implement three ways to construct a complex object (a `Computer`, with several required and optional fields) in Go — **Fluent Builder**, **Builder + Director**, and **Functional Options** — to see why "just add more constructor parameters" breaks down, and what each answer actually trades off against the others.

Only the first two are the classic GoF Builder in different dress. Functional Options isn't GoF at all — it's Go's own idiomatic answer to the exact same problem (`grpc.Dial`, `http.Server`, most logging libraries all use it). Building all three against the *same* product is what makes the trade-offs visible instead of theoretical.

---

## Why Builder exists at all

Go has no constructor overloading and no named/optional parameters. A `Computer` with 5 fields, 2 of which are optional, tempts you into:

```go
func NewComputer(cpu string, ramGB, storageGB int, gpu, os string) *Computer
```

Call it with `NewComputer("Ryzen 9", 32, 2000, "", "Windows")` and quickly lose track of which blank string means "no GPU" versus a typo. Add a sixth field and every call site needs updating. Builder (in all its forms below) exists to make construction **readable and incremental** instead of one long positional call.

---

## Folder Plan / File Structure to Create

```
builder/
├── DESIGN.md                    ← this file
├── README.md                    ← written after implementation + review
├── fluent-builder/
│   └── main.go
├── builder-with-director/
│   └── main.go
└── functional-options/
    └── main.go
```

Each folder is its own runnable `package main`, same convention as `singleton/` and `factory/`.

---

## The shared product

All three variants build the same thing:

```go
type Computer struct {
    CPU       string
    RAMGB     int
    StorageGB int
    GPU       string // optional — "" means integrated graphics, no discrete GPU
    OS        string
}
```

`CPU`, `RAMGB`, `StorageGB`, and `OS` are required. `GPU` is optional.

---

## 1. `fluent-builder/` — one builder, chained calls

### Design
```go
type ComputerBuilder struct {
    computer Computer
}

func NewComputerBuilder() *ComputerBuilder { return &ComputerBuilder{} }

func (b *ComputerBuilder) SetCPU(cpu string) *ComputerBuilder       { b.computer.CPU = cpu; return b }
func (b *ComputerBuilder) SetRAM(gb int) *ComputerBuilder           { b.computer.RAMGB = gb; return b }
func (b *ComputerBuilder) SetStorage(gb int) *ComputerBuilder       { b.computer.StorageGB = gb; return b }
func (b *ComputerBuilder) SetGPU(gpu string) *ComputerBuilder       { b.computer.GPU = gpu; return b }
func (b *ComputerBuilder) SetOS(os string) *ComputerBuilder         { b.computer.OS = os; return b }
func (b *ComputerBuilder) Build() (*Computer, error)                { /* validate required fields, return error or *Computer */ }
```

Usage:
```go
c, err := NewComputerBuilder().
    SetCPU("Ryzen 9").
    SetRAM(32).
    SetStorage(2000).
    SetOS("Windows 11").
    Build()
```

### Key invariants to verify
- Every setter returns `*ComputerBuilder` — that's what makes chaining compile
- `Build()` checks that every *required* field (`CPU`, `RAMGB`, `StorageGB`, `OS`) was actually set, and returns a clear error if not — never a silently half-built `Computer`
- Omitting `SetGPU` is valid — `GPU` staying `""` is not an error
- Order of setter calls shouldn't matter — `SetRAM(32).SetCPU(...)` must produce the same result as `SetCPU(...).SetRAM(32)`

### What this doesn't solve
Nothing stops a caller from building two wildly different, half-sensible machines by calling setters in any combination. There's no way to say "here is the recipe for a gaming PC" as a reusable, named thing — every call site re-derives its own combination of setters by hand.

---

## 2. `builder-with-director/` — separate "the steps" from "the recipe"

### Design
```go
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
func (b *GamingComputerBuilder) Build() *Computer { return &b.computer }

type OfficeComputerBuilder struct{ computer Computer }
// same methods, office-appropriate values; SetGPU is a no-op — office
// machines use integrated graphics, there is no discrete GPU step to run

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

Usage:
```go
director := Director{}
gaming := director.Construct(&GamingComputerBuilder{})
office := director.Construct(&OfficeComputerBuilder{})
```

### Key invariants to verify
- `Director.Construct` calls the five steps in the **same fixed order** regardless of which concrete `Builder` it's given — the order lives in exactly one place
- Client code (`main`) never calls `SetCPU`/`SetRAM`/etc. itself — it hands a `Builder` to the `Director` and gets a finished `*Computer` back
- Adding `ServerComputerBuilder` requires zero changes to `Director` or to `GamingComputerBuilder`/`OfficeComputerBuilder`
- `GamingComputerBuilder` and `OfficeComputerBuilder` must produce *internally consistent* machines — a "gaming" recipe shouldn't accidentally leave `GPU` empty

### What this solves that `fluent-builder` didn't
A named, reusable "recipe" (`GamingComputerBuilder`) that guarantees the same sensible combination every time, instead of trusting every call site to chain the right setters with the right values. The cost: each concrete builder's setters take no parameters — they're not configurable per-call, only per-recipe. That's a deliberate trade-off, not an oversight; flag it as one when you implement this.

---

## 3. `functional-options/` — Go's own idiom for the same problem

### Design
```go
type Option func(*Computer)

func WithCPU(cpu string) Option       { return func(c *Computer) { c.CPU = cpu } }
func WithRAM(gb int) Option           { return func(c *Computer) { c.RAMGB = gb } }
func WithStorage(gb int) Option       { return func(c *Computer) { c.StorageGB = gb } }
func WithGPU(gpu string) Option       { return func(c *Computer) { c.GPU = gpu } }
func WithOS(os string) Option         { return func(c *Computer) { c.OS = os } }

func NewComputer(opts ...Option) (*Computer, error) {
    c := &Computer{
        CPU: "default CPU", RAMGB: 8, StorageGB: 256, OS: "Linux",
    }
    for _, opt := range opts {
        opt(c)
    }
    // validate: e.g. RAMGB > 0, StorageGB > 0
    return c, nil
}
```

Usage:
```go
c, err := NewComputer(
    WithCPU("Ryzen 9"),
    WithRAM(32),
    WithStorage(2000),
)
// unset fields (OS here) fall back to the defaults NewComputer already applied
```

### Key invariants to verify
- Sensible defaults are applied **before** the options loop runs, so any `Option` the caller passes always wins over the default
- `NewComputer()` with zero options still returns a fully valid `Computer` — defaults alone must satisfy every required field
- Passing the same `Option` twice (e.g. two `WithRAM` calls) — later one wins, since options just apply in order
- Validation after the loop still catches nonsensical values an `Option` might introduce (e.g. `WithRAM(-4)`)

### How this compares to the other two
No builder *type* exists at all — `Option` is just a function, and "building" is a single variadic call. This is why it shows up constantly in Go library code: it reads almost like named parameters, without needing a chain of method calls or a separate `Builder`/`Director` pair. The trade-off: there's no equivalent of `Director`'s named, swappable "recipe" — if you want a preset "gaming defaults" bundle, you'd write a plain function returning a `[]Option`, which is close but not the same guarantee as a dedicated `GamingComputerBuilder` type.

---

## SOLID Principles Applied

| Principle | Fluent Builder | Builder + Director | Functional Options |
|---|---|---|---|
| **S** — Single Responsibility | `ComputerBuilder` only assembles; validation lives in `Build()` | `Director` only sequences steps; each `Builder` only knows its own recipe | Each `Option` sets exactly one field |
| **O** — Open/Closed | New optional field → add one setter, existing call sites unaffected | New machine type → new `Builder` implementation, `Director` untouched | New optional field → add one `Option` function, existing calls unaffected |
| **L** — Liskov Substitution | N/A (one concrete builder) | Any `Builder` implementation must honor all 5 steps + `Build()` | N/A (no interface/subtyping involved) |
| **I** — Interface Segregation | N/A | `Builder` only exposes construction steps, nothing about using the finished `Computer` | N/A |
| **D** — Dependency Inversion | Caller depends on `*ComputerBuilder` directly (no interface — there's only one) | `Director` depends on the `Builder` interface, never a concrete builder type | Caller depends on `Option`, a function type, not a concrete struct |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| Setters that don't return the builder (`fluent-builder`) | Breaks chaining — forces multi-line, non-fluent call sites |
| `Build()` returning a half-populated `Computer` with no error when required fields are missing | Defeats the entire reason to validate at construction time instead of at first use |
| `Director` accepting a concrete `*GamingComputerBuilder` parameter instead of the `Builder` interface | Reintroduces coupling to concrete types — new machine types would require new `Director` methods |
| Functional Options applying defaults *after* the options loop instead of before | Options would get silently overwritten by defaults, the opposite of the intended override behavior |
| Giving `Option` access to unexported fields from outside the package incorrectly, or exporting `Computer`'s fields when they shouldn't be mutated post-construction | Leaks mutability the pattern was supposed to contain to construction time |

---

## Test Cases to Write (per folder)

**`fluent-builder`**
- Chaining all setters then `Build()` produces a `Computer` with every field set correctly
- `Build()` without calling `SetCPU` (or any other required setter) returns a non-nil error
- Omitting `SetGPU` is **not** an error — `GPU` is simply `""`
- Setter call order doesn't change the result

**`builder-with-director`**
- `Director.Construct(&GamingComputerBuilder{})` produces a `Computer` with a non-empty `GPU`
- `Director.Construct(&OfficeComputerBuilder{})` produces a `Computer` with an empty `GPU` (or an integrated-graphics placeholder) — and the test should assert this is intentional, not a bug
- Both builders produce a fully-populated `Computer` — no field left at its zero value unless that's the recipe's intent
- Adding a third `Builder` implementation requires no changes to `Director`'s test to keep passing for the first two

**`functional-options`**
- `NewComputer()` with no options returns valid defaults, no error
- `NewComputer(WithCPU("Ryzen 9"))` overrides only `CPU`, every other field keeps its default
- `NewComputer(WithRAM(-4))` returns a non-nil error (invalid value caught after options apply)
- Passing `WithRAM(16)` then `WithRAM(32)` — final `RAMGB` is 32 (last write wins)

---

## Complexity / When to Reach for Each

| Approach | Use when | Overkill when |
|---|---|---|
| Fluent Builder | Object has several optional fields, callers assemble different combinations per call site | Only 1-2 optional fields — plain function args are simpler |
| Builder + Director | The same few "recipes" get built repeatedly and must stay internally consistent | Callers genuinely need per-call customization, not fixed presets |
| Functional Options | Idiomatic Go — public API/constructor with several optional settings, no reusable "recipe" concept needed | You need a `Director`-style guarantee that a named preset always produces the same internally-consistent result |
