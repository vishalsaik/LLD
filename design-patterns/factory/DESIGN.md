# Factory Pattern — Design Document

## Goal
Implement three progressively more capable creational patterns in Go — **Simple Factory**, **Factory Method**, and **Abstract Factory** — to understand not just how each looks, but *why* you'd reach for the next one: what specifically breaks with Simple Factory that Factory Method fixes, and what Factory Method still can't guarantee that Abstract Factory does.

Only one of the three ("Factory Method") is an official GoF pattern in the strict sense — Simple Factory is a common idiom that sets up the motivation, and Abstract Factory is a step up in scope (families of products, not one product). Building all three side by side is what makes the distinction click.

---

## Folder Plan / File Structure to Create

```
factory/
├── DESIGN.md                  ← this file
├── README.md                  ← written after implementation + review
├── simple-factory/
│   └── main.go
├── factory-method/
│   └── main.go
└── abstract-factory/
    └── main.go
```

Each folder is its own runnable `package main`, same convention as `singleton/`.

---

## 1. `simple-factory/` — one function, one switch

### Scenario
A `Notification` system that can send via Email, SMS, or Push — the classic LLD-interview warm-up.

### Interface Contract
```go
type Notification interface {
    Send(message string) error
}
```

### Concrete types
- `EmailNotification` — `Send` prints/returns something like `"Email: <message>"`
- `SMSNotification` — `"SMS: <message>"`
- `PushNotification` — `"Push: <message>"`

### The factory function
```go
func NewNotification(kind string) (Notification, error)
```
Pseudocode:
```
switch kind:
    "email" → return &EmailNotification{}, nil
    "sms"   → return &SMSNotification{}, nil
    "push"  → return &PushNotification{}, nil
    default → return nil, fmt.Errorf("unknown notification kind: %s", kind)
```

### Key invariants to verify
- Calling code depends only on the `Notification` interface, never on concrete types
- An unknown `kind` returns a clear error — never a nil `Notification` with a nil error
- `main()` should demonstrate creating all three kinds through the same function and calling `Send` polymorphically

### The problem this sets up
Adding a `WhatsAppNotification` means editing `NewNotification`'s switch statement — every new type touches the same shared function. That's a violation of the **Open/Closed Principle** (open for extension, closed for modification). Keep this friction in mind; it's the reason `factory-method/` exists.

---

## 2. `factory-method/` — push the decision into the type system

### Scenario
Same notification domain, restructured so adding a new channel never touches existing code.

### Interface Contract
```go
type Notifier interface {
    Notify(message string) error
}

type NotifierFactory interface {
    CreateNotifier() Notifier
}
```

### Concrete factories (one per product)
```go
type EmailNotifierFactory struct{}
func (EmailNotifierFactory) CreateNotifier() Notifier { return &EmailNotifier{} }

type SMSNotifierFactory struct{}
func (SMSNotifierFactory) CreateNotifier() Notifier { return &SMSNotifier{} }
```

Calling code depends only on `NotifierFactory` — it picks *which factory instance* to use (e.g., via config or DI), but never branches on a string/enum internally the way `simple-factory` does.

### Key invariants to verify
- Adding `PushNotifierFactory` requires **zero changes** to `EmailNotifierFactory`, `SMSNotifierFactory`, or any calling code — only a new file
- `main()` should hold a `[]NotifierFactory` (or similar) and call `CreateNotifier()` + `Notify()` polymorphically, with no type switch anywhere in `main`
- Genuinely Open/Closed compliant — this is the concrete, testable difference from `simple-factory`

### Why this matters beyond "less code to edit"
In `simple-factory`, the *factory function* is a central dependency every product type is coupled to. In `factory-method`, each factory is independent and swappable — this is what lets you e.g. inject a `MockNotifierFactory` in tests without touching real notification code.

---

## 3. `abstract-factory/` — families of products that must match

### Scenario
The textbook example: a UI toolkit needing a `Button` and a `Checkbox` that must come from the **same** OS family — mixing a `WindowsButton` with a `MacCheckbox` should be structurally impossible, not just a runtime convention.

### Interface Contract
```go
type Button interface {
    Render() string
}

type Checkbox interface {
    Render() string
}

type GUIFactory interface {
    CreateButton() Button
    CreateCheckbox() Checkbox
}
```

### Concrete factory families
```go
type WindowsFactory struct{}
func (WindowsFactory) CreateButton() Button     { return WindowsButton{} }
func (WindowsFactory) CreateCheckbox() Checkbox { return WindowsCheckbox{} }

type MacFactory struct{}
func (MacFactory) CreateButton() Button     { return MacButton{} }
func (MacFactory) CreateCheckbox() Checkbox { return MacCheckbox{} }
```

### Key invariants to verify
- Given a single `GUIFactory` instance, `CreateButton()` and `CreateCheckbox()` always return products from the **same family** — there is no code path that lets a caller mix `WindowsFactory.CreateButton()` with `MacFactory.CreateCheckbox()` by construction
- `main()` should pick one `GUIFactory` (e.g., based on an `os` variable) and render a full UI (button + checkbox) through it, without ever referencing `WindowsButton`/`MacButton` etc. by name outside the factory implementations

### How this differs from Factory Method
Factory Method gives you polymorphic creation of **one** product. Abstract Factory gives you polymorphic creation of a **coordinated set** of products — the guarantee isn't just "you can swap the creator," it's "everything the creator makes is guaranteed compatible with everything else it makes."

---

## SOLID Principles Applied

| Principle | Simple Factory | Factory Method | Abstract Factory |
|---|---|---|---|
| **S** — Single Responsibility | Factory function's only job is object creation | Each factory's only job is creating its one product | Each factory's only job is creating its one product family |
| **O** — Open/Closed | ❌ New type → edit the switch | ✅ New type → new file only | ✅ New family → new file only |
| **L** — Liskov Substitution | All products honor the `Notification` contract | All products honor the `Notifier` contract | All products honor `Button`/`Checkbox` contracts |
| **I** — Interface Segregation | Single-method interface, nothing to over-expose | Same | `GUIFactory` only exposes creation methods, not rendering logic |
| **D** — Dependency Inversion | Callers depend on `Notification`, not concrete types | Callers depend on `NotifierFactory`, not concrete factories | Callers depend on `GUIFactory`, never on `WindowsFactory`/`MacFactory` directly |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| Type-switching on the interface after creation (`if _, ok := n.(*EmailNotification); ok {...}`) | Reintroduces the coupling to concrete types the interface was meant to hide |
| `simple-factory`'s switch statement growing unbounded as the "real" implementation | Expected at first — that growth *is* the motivating pain point for `factory-method` |
| Abstract Factory interface exposing a method that not all families can meaningfully implement | Forces a family to fake/no-op a method — a Liskov violation; keep `GUIFactory` narrow |
| Returning concrete struct types instead of interfaces from any factory method | Leaks implementation details back to the caller, defeating the whole point |

---

## Test Cases to Write (per folder)

**`simple-factory`**
- `NewNotification("email")` returns something satisfying `Notification`, `.Send()` works
- `NewNotification("unknown")` returns a non-nil error and a nil `Notification`
- All three known kinds produce distinct concrete types behind the same interface

**`factory-method`**
- Each `XxxNotifierFactory.CreateNotifier()` returns a working `Notifier`
- Calling code exercised through the `NotifierFactory` interface only (no concrete-type references) still produces correct output per factory

**`abstract-factory`**
- `WindowsFactory` produces a `Button`/`Checkbox` pair that both self-report as "Windows"-flavored
- `MacFactory` produces a matching Mac-flavored pair
- Nothing in `main` or supporting code type-asserts down to `WindowsButton`/`MacButton` etc.

---

## Complexity / When to Reach for Each

| Pattern | Use when | Overkill when |
|---|---|---|
| Simple Factory | A handful of related types, low rate of change | — |
| Factory Method | New product types get added often; each needs its own creation logic | Only one or two products exist and they rarely change |
| Abstract Factory | Multiple *families* of related products must never be mixed | Products don't need to be coordinated with each other |
