# Logger System — Design Document

## Goal

Design a logging framework (the "design Log4j" interview prompt) that can:
- Log at ordered severities (DEBUG, INFO, WARN, ERROR, FATAL)
- Route different severities to different destinations at the same time —
  e.g. everything to the console, but only ERROR-and-above also to a file
- Format the same event differently per destination (plain text for a
  terminal, structured for a file that might later feed a log pipeline)
- Be safe to call from many goroutines logging concurrently without
  garbling output
- Let a new destination or a new severity tier be added without editing
  the code that already routes existing ones

Like `parking-lot-system/`, this wants several patterns working together —
but a *different* combination, chosen for what this problem actually
needs, not copied from the last one.

---

## Patterns used, and why each one earns its place here

### Chain of Responsibility — `Handler` / `LevelHandler`
The naive version is one function with a switch on level, writing to
whichever destinations that level maps to — every time a new severity or
a new destination combination shows up, that function gets another
branch. Modeling each severity tier as its own handler, each holding its
own `(threshold, Formatter, Appender)` and always forwarding to the next,
means "WARN and above go to the console, ERROR and above *also* go to a
file" falls out of which handlers exist and how they're ordered, not out
of conditional logic anyone has to write.

**This chain deliberately never stops early.** The textbook Chain of
Responsibility often stops at the first handler that can act (e.g. an
approval chain: the first manager with enough authority approves and the
chain ends). A logging chain needs the opposite: an ERROR event should be
seen by *every* handler whose threshold it clears, not just the first
one, because each handler represents an independent destination, not a
mutually exclusive path. `LevelHandler.Handle` acts on its own threshold
if met, then unconditionally calls `next.Handle(e)` regardless. Worth
knowing this variant exists — "does CoR always stop at the first match?"
is a common interview follow-up, and the honest answer is "depends what
the handlers represent."

### Strategy — `Formatter` and `Appender`
Two independent axes of variation, so two interfaces:
- `Formatter.Format(event) string` — what the text looks like (plain,
  JSON, ...)
- `Appender.Write(line) error` — where the text goes (console, file, ...)

Each `LevelHandler` composes one of each. A handler can pair JSON with a
file and plain text with the console using the exact same `Handler`
interface and chain-wiring code — neither `Formatter` nor `Appender` has
to know the other, or the chain, exists.

### Builder — `LoggerBuilder`
A pipeline is a variable-length, ordered list of `(level, formatter,
appender)` triples that need their `next` pointers wired up afterward.
A constructor taking all of that as positional arguments
(`NewLogger(DEBUG, fmt1, app1, ERROR, fmt2, app2, ...)`) would be
unreadable and easy to get the order wrong in. `LoggerBuilder` accumulates
handlers one `AddHandler` call at a time and only links them together in
`Build()`, so there's never a half-wired chain visible to a caller.

### Singleton — `Logger`
A `FileAppender` holds an open `*os.File`. Two independent `Logger`
instances configured to log to the same path would each open their own
file descriptor — the per-appender mutex only protects *one*
`FileAppender`'s writes against each other, not two separate
`FileAppender`s pointed at the same file. One process needs one owner of
that file handle. Same shared-mutable-resource argument as `ParkingLot`
in `parking-lot-system/`, applied here to file handles instead of parking
spots.

---

## A pattern considered and rejected: Observer for appenders

An earlier sketch of this design had `LevelHandler` fan out to *multiple*
appenders via an Observer-style notify, closer to how `parking-lot-system`
uses Observer for `DisplayBoard`s. It was dropped: in that shape, every
appender attached to a tier shares the *same* threshold and formatter,
which doesn't match how real logging setups are usually configured (a
file appender at ERROR-and-up commonly wants a different formatter than a
console appender at DEBUG-and-up). Giving each `LevelHandler` exactly one
`(formatter, appender)` pair and letting *multiple handlers* exist in the
chain — one per destination, each with its own threshold and formatter —
models that correctly, and Chain of Responsibility already does the
fan-out job at the chain level. Observer would have been solving a
problem this design doesn't have.

## A pattern considered and rejected: Decorator for formatting

Wrapping formatters (`WithTimestamp(WithColor(baseFormatter))`) is a
common textbook fit for loggers and was considered for composing
formatting concerns. Rejected here because the `Handler` chain is already
doing multi-stage processing over a `LogEvent`; stacking a second,
parallel chain-shaped mechanism (decorators) on top of the first
(handlers) for a problem two small `Formatter` implementations already
solve cleanly would be pattern-for-pattern's-sake — the same trap
`parking-lot-system/DESIGN.md` calls out for the State pattern there.

---

## Folder Plan / File Structure

One concept per Go package. `logger` is the only package that imports
`handler`; `handler` is the only package that imports `formatter` and
`appender`; nothing imports back the other way:

```
logger-system/
├── DESIGN.md                    ← this file
├── README.md
├── main.go                      — package main; wires everything, demo entry point
├── level/level.go               — LogLevel (ordered enum)
├── event/event.go               — LogEvent
├── formatter/formatter.go       — Formatter, PlainFormatter (+ exercise, see below)
├── appender/appender.go         — Appender, ConsoleAppender, FileAppender (mutex-guarded)
├── handler/
│   ├── handler.go               — Handler, LevelHandler (Chain of Responsibility)
│   └── handler_test.go          — concurrency test (-race), garbled-line detection
├── builder/builder.go           — LoggerBuilder (Builder)
└── logger/
    ├── logger.go                — Logger (Singleton) + Debug/Info/Warn/Error/Fatal
    └── logger_test.go           — regression test for a real InitLogger/GetLogger
                                    data race caught in code review, see below
```

Every identifier keeps its original name across the split (`level.LogLevel`,
not `level.Level`) — deliberately, so this file, `README.md`, both diagrams,
and both PDF reports stay accurate without a separate rename+regenerate pass.

## A bug this split could have reintroduced

`GetLogger()` used to be `return instance` — a bare, unsynchronized read of
the package-level Singleton. `sync.Once` only synchronizes goroutines that
call `Do`, so that line raced with `InitLogger`'s write on any goroutine
that hadn't itself called `InitLogger` first, which is exactly the
documented usage pattern (call `GetLogger()` from anywhere, anytime). Caught
during code review, reproduced with `go test -race`, fixed by having
`GetLogger` also call `once.Do(func(){})` — a no-op, but per the Go memory
model any call to `once.Do` on the same `Once` synchronizes-after the one
real execution, closing the gap. `logger/logger_test.go` now pins this down
permanently as `TestGetLoggerSynchronizesWithInitLogger`, so a future change
that reintroduces the bare read fails loudly under `-race` instead of
shipping quietly.

---

## Open exercise: second `Formatter`

`formatter/formatter.go` ships `PlainFormatter` fully implemented as the reference.
A `TODO` block sketches `JSONFormatter` — same interface, one method —
with the real trade-off (cheap/readable vs. machine-parseable) left to
think through while implementing it.
