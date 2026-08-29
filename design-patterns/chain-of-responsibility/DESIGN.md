# Chain of Responsibility — Design Document

## Goal
Implement an expense approval system — a request passes along a chain of approvers (Manager → Director → VP), and each one either handles it (if it's within their approval limit) or passes it to the next link, without the original caller ever knowing how many approvers exist or in what order. This is one of the more commonly cited Chain of Responsibility examples across LLD interview prep (approval chains, logging severity chains, middleware chains are all this same shape) — worth knowing this one cold since it's the most recognizable version.

Single implementation, same scope decision as `strategy/` and `adapter/` — no GoF sub-variants to build here.

---

## Why Chain of Responsibility exists — the problem it replaces

The naive version checks every threshold inline, in one function:

```go
func Approve(amount float64) string {
    if amount <= 1000 {
        return "Approved by Manager"
    } else if amount <= 5000 {
        return "Approved by Director"
    } else if amount <= 20000 {
        return "Approved by VP"
    }
    return "no approver available"
}
```

Same failure shape as every "naive switch" we've already fixed in this repo: every approval level lives in one function, adding a new level (say, a CFO tier above VP) means editing code the Manager/Director tiers already depend on, and there's no way to test "does the Director's logic work" without going through the whole function. Chain of Responsibility fixes this by giving each approver its own type that knows only its own limit and who to pass to next.

---

## Folder Plan / File Structure to Create

```
chain-of-responsibility/
├── DESIGN.md          ← this file
├── README.md          ← written after implementation + review
├── interface.go         — ApprovalHandler
├── base_handler.go       — BaseHandler (shared chaining logic via embedding)
├── approvers.go            — Manager, Director, VP
└── main.go                  — demo entry point
```

Single `package main`, same convention as every other folder in this repo.

---

## The shape

```go
type ApprovalHandler interface {
    SetNext(next ApprovalHandler) ApprovalHandler
    Approve(amount float64) string
}
```

### `BaseHandler` — shared chaining logic

Go has no classical inheritance, so instead of a GoF "AbstractHandler" base *class*, this uses **struct embedding** — every concrete approver embeds `BaseHandler` and gets `SetNext` and the "pass to next" behavior for free:

```go
type BaseHandler struct {
    next ApprovalHandler
}

func (b *BaseHandler) SetNext(next ApprovalHandler) ApprovalHandler {
    b.next = next
    return next // returning next (not the receiver) is what makes chaining reads correctly
}

func (b *BaseHandler) Next(amount float64) string {
    if b.next != nil {
        return b.next.Approve(amount)
    }
    return "no approver available for this amount"
}
```

### Concrete approvers — each knows only its own limit

```go
type Manager struct{ BaseHandler }
func (m *Manager) Approve(amount float64) string {
    if amount <= 1000 {
        return "Approved by Manager"
    }
    return m.Next(amount) // BaseHandler.Next, promoted via embedding
}

type Director struct{ BaseHandler }
func (d *Director) Approve(amount float64) string {
    if amount <= 5000 {
        return "Approved by Director"
    }
    return d.Next(amount)
}

type VP struct{ BaseHandler }
func (v *VP) Approve(amount float64) string {
    if amount <= 20000 {
        return "Approved by VP"
    }
    return v.Next(amount)
}
```

### Wiring the chain and using it

```go
manager := &Manager{}
director := &Director{}
vp := &VP{}
manager.SetNext(director).SetNext(vp) // reads left-to-right because SetNext returns "next"

manager.Approve(500)    // "Approved by Manager"
manager.Approve(3000)   // "Approved by Director"
manager.Approve(15000)  // "Approved by VP"
manager.Approve(50000)  // "no approver available for this amount"
```

The caller always talks to `manager` — it has no idea `Director` or `VP` exist, and no idea how many links are in the chain.

### Key invariants to verify
- `SetNext` returns the handler that was just linked in (`next`), not the receiver — that's specifically what makes `a.SetNext(b).SetNext(c)` chain correctly instead of always attaching to `a`
- Each handler decides handle-or-pass **independently** — no handler knows about any handler beyond the one directly after it
- A request that exceeds every handler's limit returns a clear "unhandled" result, not a panic from calling `.Approve` on a nil `next`
- Adding a `CFO` tier above `VP` requires one new file — `Manager`, `Director`, and the calling code are all untouched

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** — Single Responsibility | Each approver only knows its own threshold; `BaseHandler` only knows how to forward |
| **O** — Open/Closed | New approval tier → new type, existing approvers and calling code never change |
| **L** — Liskov Substitution | Any `ApprovalHandler` must honor the contract: handle within your limit, or forward — never silently drop a request |
| **I** — Interface Segregation | `ApprovalHandler` exposes exactly `SetNext` and `Approve` — nothing about *how* an approval is stored or logged |
| **D** — Dependency Inversion | The caller and every handler depend on `ApprovalHandler`, never on a concrete approver type |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| `SetNext` returning the receiver instead of `next` | Breaks `a.SetNext(b).SetNext(c)` — the second call would attach `c` after `a` again, not after `b` |
| A handler checking `amount` ranges belonging to *other* handlers ("if amount > 1000 and <= 5000") | Reintroduces the single-function coupling this pattern exists to remove — each handler should only know its own limit |
| Calling `.Approve` on `next` without a nil check | Panics once the chain is exhausted instead of returning a clear "unhandled" result |
| The caller iterating over a slice of handlers itself, instead of calling the first one and letting the chain forward | Defeats the point — the caller would need to know the chain's structure, which is exactly what this pattern hides |

---

## Test Cases to Write

- `manager.Approve(500)` → handled by `Manager`, never reaches `Director`
- `manager.Approve(3000)` → forwarded past `Manager`, handled by `Director`
- `manager.Approve(15000)` → forwarded past both, handled by `VP`
- `manager.Approve(50000)` → forwarded through the whole chain, returns the "unhandled" result, does not panic
- A chain with only `Manager` (no `SetNext` called) still returns "unhandled" correctly for amounts above its limit, instead of panicking on a nil `next`

---

## When to Reach for Chain of Responsibility

Use it when a request needs to be handled by exactly one of several possible handlers, and which one should handle it depends on the request itself, discovered by trying each in sequence (approval limits, logging severity, HTTP middleware, event bubbling). Skip it when you always know upfront exactly which single handler applies — a direct call or a lookup table is simpler and clearer than a chain in that case.
