# Strategy Pattern — Design Document

## Goal
Implement a payment system that supports multiple payment methods (Credit Card, PayPal, UPI) without the code that processes a checkout ever branching on *which* method is in use. This is probably the single most common Strategy-pattern interview prompt — "design a payment system," "design a ride-pricing engine," "design a compression tool with swappable algorithms" are all the same shape.

One implementation this time, not several variants — Strategy doesn't really have GoF-recognized sub-flavors the way Factory and Builder do. What matters for interviews is knowing this shape cold and being able to explain the Open/Closed win clearly.

---

## Why Strategy exists — the problem it replaces

The naive version bakes every payment method directly into the checkout logic:

```go
func (c *ShoppingCart) Checkout(method string, amount float64) error {
    switch method {
    case "creditcard":
        // credit card processing logic, inline
    case "paypal":
        // paypal processing logic, inline
    case "upi":
        // upi processing logic, inline
    default:
        return fmt.Errorf("unsupported payment method: %s", method)
    }
    return nil
}
```

Same failure mode as `simple-factory`'s switch: `ShoppingCart` now contains payment-processing logic that has nothing to do with being a cart, adding a new method means editing code that credit-card and PayPal checkouts already depend on, and there's no way to unit test PayPal's logic without going through `ShoppingCart` at all. Strategy fixes this by extracting "how to pay" into its own interchangeable type, so `ShoppingCart` only ever calls one method on an interface.

---

## Folder Plan / File Structure to Create

```
strategy/
├── DESIGN.md          ← this file
├── README.md          ← written after implementation + review
├── interface.go        — PaymentStrategy
├── strategies.go        — CreditCardPayment, PayPalPayment, UPIPayment
├── cart.go               — ShoppingCart (the "Context" that holds a strategy)
└── main.go                — demo entry point
```

Single `package main`, same convention as every other folder in this repo.

---

## Interface Contract

```go
type PaymentStrategy interface {
    Pay(amount float64) error
}
```

One method. `ShoppingCart` will only ever call `Pay` — it should never need to know anything else about how a given method works.

---

## Concrete Strategies

```go
type CreditCardPayment struct {
    Number string
}
func (c CreditCardPayment) Pay(amount float64) error {
    // validate amount > 0, validate Number is non-empty, print/return a confirmation
}

type PayPalPayment struct {
    Email string
}
func (p PayPalPayment) Pay(amount float64) error { /* same shape */ }

type UPIPayment struct {
    UPIID string
}
func (u UPIPayment) Pay(amount float64) error { /* same shape */ }
```

Each strategy validates its *own* preconditions (e.g. `CreditCardPayment` checks it has a card number, `UPIPayment` checks it has a UPI ID) and returns a clear error rather than panicking or silently succeeding on invalid input — same invariant carried over from `factory/` and `builder/`.

---

## Context: `ShoppingCart`

```go
type ShoppingCart struct {
    strategy PaymentStrategy
    total    float64
}

func (c *ShoppingCart) SetPaymentStrategy(s PaymentStrategy) {
    c.strategy = s
}

func (c *ShoppingCart) AddItem(price float64) {
    c.total += price
}

func (c *ShoppingCart) Checkout() error {
    // must handle: what happens if no strategy was ever set?
    return c.strategy.Pay(c.total)
}
```

### Key invariants to verify
- `Checkout()` calls `Pay()` on whatever strategy is currently set — swapping the payment method is purely a matter of calling `SetPaymentStrategy` again, with zero changes to `ShoppingCart`'s own code
- `Checkout()` called before any `SetPaymentStrategy` call returns a clear error — not a nil-pointer panic (`c.strategy` starts out nil; calling `.Pay` on it directly will panic if you don't guard it)
- Adding a fourth payment method (e.g. `CryptoPayment`) requires a new file only — `ShoppingCart` and every existing strategy stay untouched
- Each concrete strategy's `Pay` can be tested completely independently of `ShoppingCart`

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** — Single Responsibility | Each strategy only knows how to process its own payment method; `ShoppingCart` only knows totals and delegation |
| **O** — Open/Closed | New payment method → new file, `ShoppingCart.Checkout` never changes |
| **L** — Liskov Substitution | Any `PaymentStrategy` must honor the contract: given a valid amount, either succeed or return a real error — never panic, never silently no-op |
| **I** — Interface Segregation | `PaymentStrategy` exposes exactly `Pay` — no refund/logging/receipt methods bundled in that not every strategy needs |
| **D** — Dependency Inversion | `ShoppingCart` depends on `PaymentStrategy`, never on `CreditCardPayment` or any other concrete type |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| A type switch inside `Checkout` (`if _, ok := c.strategy.(CreditCardPayment); ok {...}`) | Reintroduces the exact coupling Strategy was meant to remove |
| `ShoppingCart` validating payment-method-specific details itself (e.g. checking card number format inline) | That validation belongs inside the concrete strategy, not the context |
| No nil-strategy guard in `Checkout()` | Calling `Checkout()` before `SetPaymentStrategy` panics instead of failing with a clear error |
| Strategies sharing mutable state through the `ShoppingCart` instead of being self-contained | Makes strategies impossible to test or reuse independently |

---

## Test Cases to Write

- `Checkout()` with `CreditCardPayment` set succeeds and reflects the cart's total
- `Checkout()` with no strategy set returns a clear, non-panic error
- Calling `SetPaymentStrategy` twice — the second call's strategy is the one used on the next `Checkout()`
- Each concrete strategy (`CreditCardPayment`, `PayPalPayment`, `UPIPayment`) has its own test, independent of `ShoppingCart`
- A strategy given invalid data (e.g. `CreditCardPayment{Number: ""}`) returns an error from `Pay`, not a panic

---

## When to Reach for Strategy

Use it when multiple interchangeable algorithms exist for the same task and the choice might change per-caller or at runtime (payment method, sorting comparator, pricing rule, compression algorithm). Skip it when there's genuinely only one algorithm with no realistic case for swapping it — an interface with one implementation forever is just indirection with no payoff.
