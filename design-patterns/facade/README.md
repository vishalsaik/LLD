# Facade Pattern — Low Level Design in Go

An order checkout system where placing an order means coordinating four independent subsystems — `Inventory`, `Payment`, `Shipping`, `Notification` — behind one simple call: `OrderFacade.PlaceOrder`.

---

## What is Facade?

Facade provides a single, simplified entry point in front of a set of independent subsystems that would otherwise all need to be called, in the right order, by every piece of code that wants to perform the task. It doesn't add new capability — every subsystem still works fine called directly — it just centralizes the coordination logic in one place.

---

## Facade vs. Adapter vs. Proxy

All three "sit in front of" something, which makes them easy to mix up:

| | What's behind it | Purpose |
|---|---|---|
| **Adapter** ([`../adapter`](../adapter)) | One thing, incompatible interface | Translate a mismatched interface into the one you need |
| **Proxy** ([`../proxy`](../proxy)) | One thing, same interface | Control whether/when the real call happens |
| **Facade** (this folder) | **Multiple** things, each its own interface | Simplify a multi-step subsystem into one easy call |

The tell: Facade coordinates *several unrelated subsystems*, not a single wrapped object. And unlike Proxy, it doesn't restrict access — `Inventory`, `Payment`, etc. are still directly usable if a caller needs finer control than `PlaceOrder` gives them. The facade is a convenience, not a gate.

---

## The subsystems — each independent

```go
type Inventory struct{}
func (i *Inventory) CheckStock(item string) bool { ... }

type Payment struct{}
func (p *Payment) ProcessPayment(amount float64) bool { ... }

type Shipping struct{}
func (s *Shipping) ArrangeShipping(item string) string { ... }

type Notification struct{}
func (n *Notification) SendConfirmation(item string) { ... }
```

None of these know the others exist. Each is independently usable and independently testable — you could call `(&Inventory{}).CheckStock("laptop")` on its own with zero setup.

## The facade — coordinates them behind one call

```go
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

The critical detail: each step **short-circuits** on failure. An out-of-stock item never reaches `ProcessPayment` — you'd never want to charge a customer for something you can't ship. A failed payment never reaches `ArrangeShipping`/`SendConfirmation`. Verified by running it:

```
--- out of stock ---
inventory: checking stock for "out-of-stock-item"
error: out-of-stock-item is out of stock          ← stops here, never charges

--- payment fails ---
inventory: checking stock for "mouse"
payment: charging -5.00
error: payment failed for amount -5.00             ← stops here, never ships
```

## The client — one call instead of four

```go
facade := NewOrderFacade()
if err := facade.PlaceOrder("laptop", 999.99); err != nil {
    // handle failure
}
```

The client never has to know or re-derive the correct order (stock → payment → shipping → notification) — that knowledge lives in exactly one place.

---

## Key Invariants Verified

1. `PlaceOrder` stops at the first failing step — later subsystems are never called once an earlier one fails
2. Each subsystem works correctly called on its own, with no dependency on `OrderFacade`
3. `OrderFacade` adds no logic of its own beyond sequencing — every line either checks a result or delegates to a subsystem

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** | Each subsystem owns exactly one concern; `OrderFacade`'s only job is sequencing them correctly |
| **O** | Adding a new step (e.g. a `Loyalty` subsystem) means one new call inside `PlaceOrder` — existing subsystems don't change |
| **I** | Each subsystem exposes only what it needs — `Inventory` knows nothing about payments |
| **D** | Not the focus of this pattern — `OrderFacade` intentionally owns and constructs concrete subsystems; the benefit here is coordination, not swappability |

---

## When to Reach for Facade

Use it when a task requires coordinating several independent subsystems in a specific order, and callers shouldn't have to re-derive that sequence themselves. Skip it when there's only one subsystem involved — wrapping a single call in another single call adds a layer with no simplification benefit.

---

## References
- [Facade Pattern — Refactoring Guru](https://refactoring.guru/design-patterns/facade)
