# Chain of Responsibility — Pattern Guide

## What problem does it solve?

The naive approach puts every routing decision in one function:

```go
func handle(input int) string {
    if input <= 1000 { return "Manager" }
    if input <= 5000 { return "Director" }
    return "unhandled"
}
```

Adding a new tier means editing this function — everything is coupled.
CoR fixes this by giving each handler its own type, its own rule, and a pointer to whoever comes next.
The caller only talks to the first handler. The chain does the rest invisibly.

---

## The 4 pieces — always the same

```
PIECE 1 — Request struct
    What flows through the chain.
    Immutable (stopping) or mutated per hop (non-stopping with remainder).

PIECE 2 — Handler interface
    Defines the contract every handler must satisfy.
    SetNext(next Handler) Handler   ← wire the chain
    Handle/Process(r Request)       ← act on the request

PIECE 3 — BaseHandler struct
    Shared plumbing. Embedded in every concrete handler.
    Holds `next Handler` field.
    Implements SetNext (store + return next).
    Implements Next (nil-safe delegate to next).
    Does NOT implement Process/Handle — has no business logic.

PIECE 4 — Concrete handlers
    Each owns exactly one rule (threshold, denomination, tier).
    Embed BaseHandler → get SetNext promoted for free.
    Implement Process/Handle themselves.
```

---

## Template (copy for any new system)

```go
// piece 1 — request
type Request struct { /* fields */ }

// piece 2 — interface
type Handler interface {
    SetNext(next Handler) Handler
    Process(r Request) string
}

// piece 3 — base handler
type BaseHandler struct {
    next Handler
}
func (b *BaseHandler) SetNext(next Handler) Handler {
    b.next = next
    return next           // return next, NOT b — critical for chaining
}
func (b *BaseHandler) Next(r Request) string {
    if b.next != nil {
        return b.next.Process(r)
    }
    return "unhandled"
}

// piece 4 — concrete handler
type ConcreteHandler struct { BaseHandler }
func (h *ConcreteHandler) Process(r Request) string {
    if h.canHandle(r) {
        return "handled"           // stopping: return here
        // non-stopping: act, then fall through to forward
    }
    return h.Next(r)              // forward remainder or unhandled request
}

// main — wire and call
a := &ConcreteHandlerA{}
b := &ConcreteHandlerB{}
c := &ConcreteHandlerC{}
a.SetNext(b).SetNext(c)          // left-to-right, returns next each time
a.Process(request)               // always call the first handler only
```

---

## Two variants

### Stopping chain
First handler that can handle the request acts. Chain stops. Remainder never forwarded.

```
Request → [A: can handle?] → YES → done, B and C never see it
                           → NO  → [B: can handle?] → YES → done
                                                     → NO  → [C] → ...
```

**In Process():**
```go
func (h *HandlerA) Process(r Request) string {
    if h.canHandle(r) {
        return "handled by A"     // ← returns, stops the chain
    }
    return h.Next(r)              // ← only forwards if NOT handled
}
```

**Real examples:**
- Expense approval (Manager → Director → VP)
- Support tickets (FrontDesk → TechSupport → Engineer)
- HTTP auth middleware (first failing check rejects, rest never run)

---

### Non-stopping chain
Every handler sees the request. Each acts if its condition is met, then always forwards.

```
Request → [A: condition met?] → YES → act + forward
                              → NO  → forward
        → [B: condition met?] → YES → act + forward
                              → NO  → forward
        → [C] → ...
```

**In Process():**
```go
func (h *HandlerA) Handle(e Event) {
    if h.conditionMet(e) {
        h.act(e)                  // ← acts if condition met
    }
    if h.next != nil {
        h.next.Handle(e)          // ← ALWAYS forwards, no return guard
    }
}
```

**Real examples:**
- Logger (DEBUG handler logs + forwards, WARN handler logs + forwards, ERROR handler logs + forwards)
- ATM dispensing (₹500 handler takes its notes + forwards remainder, ₹200 does same, ₹100 does same)
- Notification system (Email fires + SMS fires + Push fires — all independent)

---

## Stopping vs Non-stopping — side by side

```
                    STOPPING                NON-STOPPING
─────────────────────────────────────────────────────────
Who acts?           First match only        All matching handlers
Forward when?       Only if NOT handled     Always
Return in Process?  Yes, on match           No unconditional return
Request mutated?    Never                   Sometimes (ATM remainder)
Chain exhausted?    "unhandled" fallback     All handlers ran, done
─────────────────────────────────────────────────────────
```

---

## The SetNext trap

`SetNext` must return `next`, NOT the receiver (`b`).

```go
// CORRECT — returns next
func (b *BaseHandler) SetNext(next Handler) Handler {
    b.next = next
    return next    // a.SetNext(b) returns b → b.SetNext(c) attaches c after b
}

// WRONG — returns receiver
func (b *BaseHandler) SetNext(next Handler) Handler {
    b.next = next
    return b       // a.SetNext(b) returns a → a.SetNext(c) attaches c after a again
}                  // b is orphaned, never in the chain
```

Trace with correct version:
```
a.SetNext(b)  → stores b in a.next, returns b
b.SetNext(c)  → stores c in b.next, returns c
Chain: a → b → c  ✓
```

---

## Why BaseHandler is optional but recommended

| Without BaseHandler | With BaseHandler |
|---|---|
| Pattern still works | Pattern still works |
| SetNext copy-pasted into every handler | SetNext written once, promoted via embedding |
| next field duplicated in every struct | next field in one place |
| Adding a new handler = copy-paste 8 lines | Adding a new handler = embed + write Process |

`BaseHandler` is a **DRY convenience**, not a pattern requirement.
`Handler interface` is the actual load-bearing piece — remove it and the chain breaks.

---

## When to use CoR

Use it when:
- A request needs to pass through multiple potential handlers
- Which handler acts depends on the request itself
- You want to add/remove handlers without touching existing code
- Multiple handlers might need to act on the same request (non-stopping)

Skip it when:
- You always know upfront which single handler applies → direct call
- There are only 2 handlers and they never change → simple if/else

---

## Systems built in this repo

| System | Variant | Thresholds |
|---|---|---|
| Expense Approval | Stopping | Manager ≤1000, Director ≤5000, VP ≤20000 |
| Support Tickets | Stopping | FrontDesk ≤1, TechSupport ≤3, Engineer ≤5 |
| Logger | Non-stopping | DEBUG≥0, WARN≥2, ERROR≥3 |
| ATM Withdrawal | Non-stopping | ₹500, ₹200, ₹100 denominations |
