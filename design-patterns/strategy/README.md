# Strategy Pattern — Low Level Design in Go

A payment system that supports multiple payment methods — Credit Card, Paytm, PayPal — without the checkout code ever branching on which one is in use. Probably the single most common Strategy-pattern interview prompt: "design a payment gateway," "design ride pricing," "design a compression tool with swappable algorithms" are all this same shape.

---

## What is Strategy?

Strategy extracts a family of interchangeable algorithms behind one interface, so the code that *uses* an algorithm never needs to know — or change — which concrete one is plugged in.

---

## The problem it replaces

The naive version bakes every payment method directly into checkout:

```go
func (p *PaymentProcessor) ProcessPayment(method string, amount int) error {
    switch method {
    case "creditcard":
        // credit card logic, inline
    case "paytm":
        // paytm logic, inline
    case "paypal":
        // paypal logic, inline
    default:
        return fmt.Errorf("unsupported method: %s", method)
    }
    return nil
}
```

Same failure mode as `simple-factory`'s switch: `PaymentProcessor` now contains payment logic that has nothing to do with processing a cart total, adding a new method means editing code every other method already depends on, and PayPal's logic can't be tested without going through `PaymentProcessor` at all.

---

## The fix

```go
type PaymentStrategy interface {
    pay(amount int)
}

type CreditCard struct{ UUID string }
func (c *CreditCard) pay(amount int) { /* ... */ }

type Paytm struct{ Pin string }
func (c *Paytm) pay(amount int) { /* ... */ }

type PayPal struct{ Id string }
func (c *PayPal) pay(amount int) { /* ... */ }
```

```go
type PaymentProcessor struct {
    strategy PaymentStrategy
    amount   int
}

func (p *PaymentProcessor) SetPaymentstrategy(s PaymentStrategy) {
    p.strategy = s
}

func (c *PaymentProcessor) ProcessPayment() error {
    if c.strategy == nil {
        return errors.New("no payment strategy set")
    }
    c.strategy.pay(c.amount)
    return nil
}
```

```go
processor := &PaymentProcessor{amount: 500}
processor.SetPaymentstrategy(&CreditCard{UUID: "card-1234"})
processor.ProcessPayment()

processor.SetPaymentstrategy(&PayPal{Id: "user@example.com"})
processor.ProcessPayment() // same processor, different behavior — no code changed
```

---

## Two things worth remembering from building this

### 1. `SetPaymentstrategy` must use a pointer receiver

```go
func (p *PaymentProcessor) SetPaymentstrategy(s PaymentStrategy) {
    p.strategy = s
}
```

A **value** receiver (`func (p PaymentProcessor) ...`) would copy the whole struct into `p` on every call — `p.strategy = s` would set the field on that throwaway copy, and the original `PaymentProcessor` would never see the change. Its `strategy` field would stay `nil` forever, and the next `ProcessPayment()` call would panic trying to call a method on a nil interface. Any method that mutates the receiver's fields needs a pointer receiver — this is the exact same rule that mattered for the mutex methods back in `singleton/`.

### 2. Guard the "no strategy set" case explicitly

```go
func (c *PaymentProcessor) ProcessPayment() error {
    if c.strategy == nil {
        return errors.New("no payment strategy set")
    }
    ...
}
```

`strategy` starts out as a nil interface until `SetPaymentstrategy` is called. Without this check, calling `ProcessPayment()` before setting a strategy panics instead of failing with a message that tells you what actually went wrong.

---

## Key Invariants Verified

1. `ProcessPayment()` calls whatever strategy is currently set — swapping payment methods is purely `SetPaymentstrategy` again, zero changes to `PaymentProcessor`'s own logic
2. `ProcessPayment()` called before any strategy is set returns a clear error, not a panic
3. Adding a fourth payment method requires a new file only — `PaymentProcessor` and every existing strategy stay untouched
4. Each concrete strategy's `pay` method can be exercised independently of `PaymentProcessor`

---

## When to Reach for Strategy

Use it when multiple interchangeable algorithms exist for the same task and the choice might change per-caller or at runtime. Skip it when there's genuinely only one algorithm with no realistic case for swapping it — an interface with a single implementation forever is indirection with no payoff.

---

## References
- [Strategy Pattern — Refactoring Guru](https://refactoring.guru/design-patterns/strategy)
