# Facade Pattern — Design Document

## Goal
Implement an order checkout system where placing an order requires coordinating four independent subsystems — `Inventory`, `Payment`, `Shipping`, `Notification` — behind one simple `PlaceOrder` call. This is the classic Facade example (also commonly seen as "home theater system" or "compiler subsystems") — a caller who just wants to place an order shouldn't need to know the correct sequence of four separate subsystem calls, or handle each one's own failure cases individually.

Single implementation, same scope decision as the last several patterns.

---

## Facade vs. the patterns already in this repo

Facade is easy to confuse with Adapter and Proxy since all three "sit in front of" something. The distinction:

| | What's behind it | Purpose |
|---|---|---|
| **Adapter** ([`adapter/`](../adapter)) | One thing, incompatible interface | Translate a mismatched interface into the one you need |
| **Proxy** ([`proxy/`](../proxy)) | One thing, same interface | Control whether/when the real call happens |
| **Facade** (this folder) | **Multiple** things, each with its own interface | Simplify a complex multi-step subsystem into one easy call |

The tell: Facade doesn't wrap a single object's interface — it *coordinates several unrelated subsystems* that would otherwise all need to be called, in the right order, by every piece of client code that wants to do the thing. And unlike Proxy, Facade doesn't restrict access — callers can still reach `Inventory`/`Payment`/etc. directly if they need finer control; the facade is a convenience, not a gate.

---

## Folder Plan / File Structure to Create

```
facade/
├── DESIGN.md          ← this file
├── README.md          ← written after implementation + review
├── inventory.go         — Inventory subsystem
├── payment.go             — Payment subsystem
├── shipping.go              — Shipping subsystem
├── notification.go            — Notification subsystem
├── order_facade.go              — OrderFacade (the simplified entry point)
└── main.go                        — demo entry point
```

Single `package main`, same convention as every other folder in this repo.

---

## The subsystems — each independent, each with its own concern

```go
type Inventory struct{}
func (i *Inventory) CheckStock(item string) bool { /* true if in stock */ }

type Payment struct{}
func (p *Payment) ProcessPayment(amount float64) bool { /* true if charge succeeds */ }

type Shipping struct{}
func (s *Shipping) ArrangeShipping(item string) string { /* returns a tracking ID */ }

type Notification struct{}
func (n *Notification) SendConfirmation(item string) { /* e.g. prints/sends confirmation */ }
```

None of these know the others exist. Each is independently usable and independently testable.

## The facade — coordinates all four behind one call

```go
type OrderFacade struct {
    inventory    *Inventory
    payment      *Payment
    shipping     *Shipping
    notification *Notification
}

func NewOrderFacade() *OrderFacade {
    return &OrderFacade{
        inventory:    &Inventory{},
        payment:      &Payment{},
        shipping:     &Shipping{},
        notification: &Notification{},
    }
}

func (f *OrderFacade) PlaceOrder(item string, amount float64) error {
    if !f.inventory.CheckStock(item) {
        return fmt.Errorf("%s is out of stock", item)
    }
    if !f.payment.ProcessPayment(amount) {
        return fmt.Errorf("payment failed for amount %.2f", amount)
    }
    tracking := f.shipping.ArrangeShipping(item)
    f.notification.SendConfirmation(item)
    fmt.Printf("order placed for %s, tracking: %s\n", item, tracking)
    return nil
}
```

## The client — one call instead of four

```go
facade := NewOrderFacade()
if err := facade.PlaceOrder("laptop", 999.99); err != nil {
    // handle failure
}
```

### Key invariants to verify
- `PlaceOrder` stops at the first failing step — if `CheckStock` fails, `ProcessPayment` must never run (don't charge for something out of stock)
- Each subsystem (`Inventory`, `Payment`, `Shipping`, `Notification`) is usable and testable entirely on its own, with no dependency on `OrderFacade`
- `OrderFacade` doesn't add new behavior of its own — every step it performs is just calling an existing subsystem method in the right order
- The client never has to know the correct sequence (stock → payment → shipping → notification) — that ordering knowledge lives in exactly one place, `PlaceOrder`

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** — Single Responsibility | Each subsystem owns exactly one concern; `OrderFacade`'s only job is sequencing them correctly |
| **O** — Open/Closed | Adding a new step (e.g. a `Loyalty` points subsystem) means adding a call inside `PlaceOrder` — existing subsystems don't change |
| **L** — Liskov Substitution | N/A here — no interface polymorphism between subsystems, they're unrelated concerns, not interchangeable implementations |
| **I** — Interface Segregation | Each subsystem exposes only what it needs to — `Inventory` doesn't know about payments, `Payment` doesn't know about shipping |
| **D** — Dependency Inversion | Not the focus of this pattern — `OrderFacade` intentionally depends on concrete subsystems it owns and constructs; the benefit here is coordination, not swappability |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| Continuing to the next step after an earlier one fails (e.g. charging payment even though stock check failed) | The whole point of centralizing the sequence is to get the failure handling right, in one place |
| Subsystems calling each other directly (e.g. `Payment` calling `Shipping`) | Reintroduces hidden coupling between subsystems that should stay independent — all coordination belongs in the facade |
| `OrderFacade` reimplementing subsystem logic instead of delegating to it | Facade should coordinate existing subsystems, not become a fifth subsystem itself |
| Preventing direct access to subsystems entirely | Facade is a convenience layer, not an access-control layer — that's what Proxy is for. Advanced callers should still be able to use `Inventory`/`Payment` directly if the simple path doesn't fit their needs |

---

## Test Cases to Write

- `PlaceOrder` with an in-stock item and successful payment succeeds and returns a nil error
- `PlaceOrder` with an out-of-stock item returns an error and never calls `ProcessPayment`
- `PlaceOrder` with a failing payment returns an error and never calls `ArrangeShipping`/`SendConfirmation`
- Each subsystem can be constructed and exercised directly, with no `OrderFacade` involved at all

---

## When to Reach for Facade

Use it when a task requires coordinating several independent subsystems in a specific order, and you want callers to have one simple entry point instead of re-deriving that sequence themselves everywhere it's needed. Skip it when there's only one subsystem involved — wrapping a single call in another single call adds a layer with no simplification benefit.
