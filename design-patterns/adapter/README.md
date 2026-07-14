# Adapter Pattern — Low Level Design in Go

A payment system that talks to two incompatible third-party SDKs — Stripe and RazorPay — through one common interface, without either SDK ever knowing the other exists.

---

## What is Adapter?

Adapter makes an existing, incompatible interface work with code that expects a different one — **without modifying either side**. It doesn't add new behavior; it translates calls from the shape your code expects into the shape that already exists.

This is different from `strategy/`: Strategy is many algorithms *designed together from the start* to implement one interface. Adapter is bridging to code that **already existed, wasn't designed with your interface in mind**, and usually can't be changed — a third-party SDK, a legacy system, an external API.

---

## The three roles

**Target** — the interface your code already expects:
```go
type PaymentProcessor interface {
    pay(amount int)
}
```

**Adaptee** — the existing, incompatible SDKs, each with their own shape:
```go
type stripeClient struct{}
func (c *stripeClient) MakePayment(cardNumber string, amountInCents int) { /* real Stripe call */ }

type razorClient struct{}
func (c *razorClient) MakePayment(cardNumber string, amountInCents int64) { /* real RazorPay call */ }
```

Notice these aren't just differently *named* — `stripeClient` takes `int`, `razorClient` takes `int64`. That mismatch is the realistic part: two SDKs rarely agree on argument types either.

**Adapter** — implements `PaymentProcessor`, but internally delegates to (and translates for) an adaptee:
```go
type stripe struct {
    cardNumber string
    client     *stripeClient
}

func newStripe(cardNumber string) *stripe {
    return &stripe{cardNumber: cardNumber, client: &stripeClient{}}
}

func (s *stripe) pay(amount int) {
    s.client.MakePayment(s.cardNumber, amount)
}
```

```go
type razorPay struct {
    cardNumber string
    client     *razorClient
}

func newRazorPay(cardNumber string) *razorPay {
    return &razorPay{cardNumber: cardNumber, client: &razorClient{}}
}

func (s *razorPay) pay(amount int) {
    s.client.MakePayment(s.cardNumber, int64(amount)) // real translation: int → int64
}
```

**Client** — picks an adapter, never touches `stripeClient`/`razorClient` directly:
```go
var processor PaymentProcessor
switch selectedMethod {
case "stripe":
    processor = newStripe("303")
case "razorpay":
    processor = newRazorPay("606")
}
processor.pay(303)
```

---

## Two things worth remembering from building this

### 1. Adding a field to an adapted type breaks unkeyed struct literals

Once `stripe` gained a `client` field alongside `cardNumber`, the original call site broke:

```go
processor = &stripe{"303"}
// too few values in struct literal of type stripe
```

An **unkeyed** struct literal (`&stripe{"303"}`) sets fields by position — it silently assumes you're providing a value for every field, in order. The moment the struct's shape changes, every unkeyed literal calling it breaks (or worse, on a struct where it still type-checks, silently assigns to the wrong field). The fix is a constructor:

```go
func newStripe(cardNumber string) *stripe {
    return &stripe{cardNumber: cardNumber, client: &stripeClient{}}
}
```

Now the call site (`newStripe("303")`) never needs to know or care that `stripe` even has a `client` field — construction details stay encapsulated, exactly like `newEmailNotification()` in `factory/` and `NewComputerBuilder()` in `builder/`.

### 2. It's easy to accidentally build Strategy instead of Adapter

The first draft of this had `stripe.pay(amount int)` and `razorPay.pay(amount int)` implementing `PaymentProcessor` directly — no incompatible SDK underneath at all. That's not wrong code, but it's not Adapter either — it's structurally identical to `strategy/`'s interchangeable strategies. The signal that something is genuinely an *adapter* is that it wraps a type with a **different method name and/or signature** (`MakePayment(cardNumber string, amountInCents int)` vs the `pay(amount int)` it needs to expose) and does real translation work in between — here, an actual `int` → `int64` conversion between the two fake SDKs.

---

## Key Invariants Verified

1. `stripe`/`razorPay` never expose `MakePayment` to callers — only `pay`, matching `PaymentProcessor`
2. `stripeClient`/`razorClient` are never modified — the whole premise is bridging to code you can't change
3. Adding a third provider means a new adaptee + a new adapter file — `PaymentProcessor` and the calling code never change
4. Each adapter can be constructed and tested independently of the others

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** | Each adapter only translates calls for one SDK; no real payment logic lives in the adapter itself |
| **O** | New provider → new adaptee + adapter file, `PaymentProcessor` untouched |
| **L** | Any `PaymentProcessor` implementation is fully substitutable — callers can't tell `stripe` and `razorPay` apart |
| **I** | `PaymentProcessor` exposes exactly `pay` — callers are never exposed to `MakePayment` |
| **D** | Calling code depends on `PaymentProcessor`, never on `stripeClient`/`razorClient` directly |

---

## When to Reach for Adapter

Use it when you need existing code to work with an interface it wasn't written for — wrapping a third-party SDK, supporting multiple external APIs behind one internal interface, migrating off legacy code incrementally. Skip it when you control both sides and can just change one interface to match the other directly.

---

## References
- [Adapter Pattern — Refactoring Guru](https://refactoring.guru/design-patterns/adapter)
