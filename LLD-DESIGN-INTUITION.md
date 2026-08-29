# How to Think Through an LLD Design

A repeatable method for the question that actually matters more than any
pattern name: *which class fits where, and when does something need to be
an interface?* Worked through using [parking-lot-system/](parking-lot-system/)
as the running example — refer back to this whenever a new system in this
repo (or an interview prompt) has you staring at a blank file not sure
where to start.

---

## The four questions, in order

Run these over the requirements every time, before writing a single type:

1. **Nouns → structs.** Underline every noun in the problem statement.
   Each one is a candidate for its own type.
2. **Verbs → methods, assigned to an owner.** Underline every verb. Ask
   "whose job is this?" — that noun gets the method.
3. **For each noun: "could *this specific thing* vary in a way the rest of
   the system shouldn't have to know about?"** Yes → interface. No → just
   a struct. This is the question people skip, and it's the one that
   actually decides whether you end up with a clean design or an
   interface for everything (or nothing).
4. **Find the one orchestrator.** The class whose entire job is
   coordinating the others. Everything flows into it; it flows into
   nothing further up.

The rest of this doc is question 3 and question 4, worked in detail,
because they're where the judgment calls live.

---

## Step 1 — dumb data holders first

Start with the nouns that are just *facts*, not *policy*.

[`vehicle/vehicle.go`](parking-lot-system/vehicle/vehicle.go) — `Vehicle`
is a plate and a type. No interface. Ask question 3: *does "vehicle-ness"
vary in a way the rest of the system needs shielding from?* No — a `Car`
and a `Truck` don't *behave* differently, they're just tagged differently.
The system only ever looks the type up in a table
([`parkingspot/parkingspot.go`](parking-lot-system/parkingspot/parkingspot.go)'s
`CanFit`, [`payment/payment.go`](parking-lot-system/payment/payment.go)'s
`RatePerHour`). That's a **data difference**, not a **behavior
difference** — an `iota` enum is the right tool, not a `Vehicle` interface
with `Car`/`Truck` implementing it.

> **The most common LLD over-engineering mistake:** seeing "three kinds of
> X" and reaching for `interface X` with three implementers. The test
> isn't "are there multiple kinds" — it's "do the kinds need different
> **code**, or just different **data**?"

[`ticket/ticket.go`](parking-lot-system/ticket/ticket.go) is the same
story — five fields and a constructor, no behavior beyond remembering
something. Pure record, no interface.

[`parkingspot/parkingspot.go`](parking-lot-system/parkingspot/parkingspot.go)
is *almost* pure data, but earns two small methods, `Assign`/`Vacate` —
because occupancy is mutable state that must never go inconsistent (you
can't occupy an already-occupied spot). That's a *different* question
from "does this vary": it's "does this need to protect an invariant."
When a struct protects an invariant, give it methods instead of letting
outside code poke its fields directly.

---

## Step 2 — where the first real interface earns its place

[`observer/observer.go`](parking-lot-system/observer/observer.go):
`FloorObserver` is the first interface in the system. Why here and not on
`ParkingFloor` itself?

Ask question 3 again: *does "floor-ness" vary?* No — one shape of floor.
But *what happens when a floor's occupancy changes* absolutely varies: a
console board prints text, a mobile app pushes a notification, a
dashboard updates a chart.

> **The interface goes around the part that varies, not around the part
> that triggered it.** `ParkingFloor` stays one concrete type;
> `FloorObserver` is the seam.

The tell: any time you're asking "how do I let A tell B, C, and D about
something, without A needing to know what B, C, and D are" — that's
Observer, and the interface belongs on the *listener* side.

---

## Step 3 — the interfaces the requirements hand you directly

[`assignment/assignment.go`](parking-lot-system/assignment/assignment.go)
(`SpotAssignmentStrategy`) and
[`payment/payment.go`](parking-lot-system/payment/payment.go)
(`FeeStrategy`) aren't subtle. The requirements themselves say "different
garages want different pricing" and "different garages want different
spot-picking rules."

> **When the requirements use the word "policy," "rule," "depends on the
> garage/config" — that's the interface boundary being handed to you.**
> You don't have to go looking for it.

Notice the shape of both interfaces once you find them: **one method
each.** `FindSpot(...)`. `Calculate(...)`. Isolate a single "how" behind
one verb, confirm multiple genuinely different answers are plausible,
and that's the whole interface. A fat interface with five methods is
usually a sign the boundary was drawn in the wrong place — you're
probably bundling two different "how"s into one seam.

---

## Step 4 — the orchestrator, and why it's allowed to know everyone

[`parkinglot/parkinglot.go`](parking-lot-system/parkinglot/parkinglot.go)
imports `assignment`, `parkingfloor`, `payment`, `ticket`, `vehicle` —
every other package. That's not sloppy coupling, it's *the one place
allowed that many imports*, because coordinating those five things is its
entire job.

Finding this class in a new problem: **it's usually named after the
system itself.** "Design a parking lot" → `ParkingLot`. "Design a logger"
→ `Logger`. It's the class an outside caller talks to —
[`main.go`](parking-lot-system/main.go) only ever calls
`parkinglot.GetParkingLot(...)`; it constructs the pieces (`vehicle`
factory, a floor, a strategy) and hands them over, then only ever touches
`lot` again.

> **The dependency rule:** draw an arrow for every "package X uses
> package Y." If you ever want `parkingfloor` to import `parkinglot` —
> "the floor needs to check something on the lot" — stop. That's the
> signal a responsibility is misplaced: either `ParkingLot` is doing
> something that belongs on `ParkingFloor`, or the floor needs a
> narrower interface passed *into* it. The orchestrator points down at
> everyone; nobody points back up at it.

And notice why `ParkingLot` itself isn't an interface: could
"parking-lot-ness" vary? Not really — there's one authoritative garage
per process, which is *why* it's a Singleton
([`parkinglot.go`](parking-lot-system/parkinglot/parkinglot.go)'s
`GetParkingLot`). It doesn't need to be swappable, it needs to be
*unique*. Different question, different pattern.

---

## Quick reference: signal in the requirements → pattern to reach for

| If the requirements say (or imply)... | Reach for | Example here |
|---|---|---|
| A noun with only data, no varying behavior | Plain struct (+ maybe an enum field) | `Vehicle`, `Ticket` |
| A noun that must protect an invariant | Struct with guarded methods, not public fields | `ParkingSpot.Assign/Vacate` |
| "how X works" could plausibly differ, and the rest of the system shouldn't care which | Interface, Strategy pattern | `SpotAssignmentStrategy`, `FeeStrategy` |
| Something needs to react to a change without being tightly coupled to what changed | Interface, Observer pattern | `FloorObserver` |
| There must be exactly one of something, system-wide | Singleton | `ParkingLot` |
| Construction has several optional pieces assembled in order | Builder | see `logger-system`'s `LoggerBuilder` |
| A request should pass through independent stages that each decide whether to act | Chain of Responsibility | see `logger-system`'s `Handler` chain |
| One class needs to coordinate several others | That's your orchestrator — let it import everyone, let no one import it | `ParkingLot` |

---

## Does this generalize? (fast pass over logger-system)

Same four questions, different system, same shape falls out:

- `level.LogLevel`, `event.LogEvent` — pure data, no interface (same as `Vehicle`/`Ticket`).
- `formatter.Formatter`, `appender.Appender` — two interfaces, because "what the text looks like" and "where it goes" are both explicit "how" axes the requirements call out (same as `assignment`/`payment`).
- `handler.Handler` — also an interface, but for a different reason than Strategy: it's not "pick one implementation," it's "each stage decides independently whether to act, then forwards" (Chain of Responsibility — a distinct shape from Strategy worth telling apart).
- `logger.Logger` — the orchestrator. Named after the system. Everything flows into it.

If you can re-derive that mapping cold before reading
[`logger-system/DESIGN.md`](logger-system/DESIGN.md), the method has
actually landed.

---

## Try it yourself

Open exercise, deliberately left unanswered here — work it through with
the four questions before checking your instinct against the code:

> A new requirement: large vehicles get charged a $5 surcharge if they're
> parked on a floor above the 3rd. Where does that logic go? Does it need
> a new interface, or does it fit inside something that already exists?

---

## Common mistakes this method heads off

- **Interface-itis** — giving every noun an interface "for flexibility"
  before anything actually needs to vary. Costs: one more file, one more
  hop to read, for zero present benefit. Wait for question 3 to actually
  say yes.
- **Fat interfaces** — bundling two unrelated "how"s into one interface
  because they happen to live on the same noun. Split them; they'll vary
  on different schedules.
- **The orchestrator importing nothing, and everything importing the
  orchestrator** — inverted from what you want. If leaf types need to
  call back into the orchestrator, that's usually a sign the orchestrator
  is holding logic that belongs closer to the leaf.
- **Reaching for a named pattern before naming the problem** — "should
  this be a Strategy?" is the wrong first question. "Does this vary, and
  should the rest of the system be shielded from how?" is the right one;
  the pattern name is just what you call the answer once you have it.
