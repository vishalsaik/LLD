# Logger System — Low Level Design in Go

A logging framework — the "design Log4j" interview prompt: log at ordered
severities, route different severities to different destinations at once
(everything to the console, only errors also to a file), format each
destination independently, and stay correct when many goroutines log at
the same time.

Run it:

```
go run .
```

---

## Patterns, in one line each

| Pattern | Where | Why |
|---|---|---|
| Chain of Responsibility | `Handler`, `LevelHandler` | Each severity tier is an independent handler with its own destination; routing falls out of which handlers exist, not conditional logic |
| Strategy ×2 | `Formatter`, `Appender` | What the text looks like and where it goes are independent axes of variation |
| Builder | `LoggerBuilder` | A pipeline is an ordered, variable-length list of handlers that need wiring — not a telescoping constructor |
| Singleton | `Logger` | One process, one owner of any open file handles behind a `FileAppender` |

Full rationale — including two patterns considered and **rejected**
(Observer for appenders, Decorator for formatting) — is in
[DESIGN.md](DESIGN.md).

---

## Flow

```
Logger.Error(message)
        │
        ▼
NewLogEvent(ERROR, message)
        │
        ▼
chain.Handle(event)                 ← head of the Chain of Responsibility
        │
        ├─► DEBUG handler:  ERROR ≥ DEBUG  → Formatter.Format → ConsoleAppender.Write
        │         │
        │         ▼ always forwards
        └─► ERROR handler:  ERROR ≥ ERROR  → Formatter.Format → FileAppender.Write
                  │
                  ▼ always forwards (no more handlers — chain ends)
```

A DEBUG-level event would hit the console handler but stop short of the
file handler's threshold — same chain, no branching code anywhere to
decide that.

---

## Packages

One concept per package — `logger` is the only one that imports `handler`;
`handler` is the only one that imports `formatter` and `appender`.

```
level/level.go            — LogLevel (ordered enum)
event/event.go             — LogEvent
formatter/formatter.go       — Formatter, PlainFormatter (+ exercise, see below)
appender/appender.go           — Appender, ConsoleAppender, FileAppender (mutex-guarded)
handler/handler.go               — Handler, LevelHandler (Chain of Responsibility)
handler/handler_test.go            — concurrency test (-race), garbled-line detection
builder/builder.go                   — LoggerBuilder (Builder)
logger/logger.go                       — Logger (Singleton)
logger/logger_test.go                    — regression test for an InitLogger/GetLogger race
main.go                                    — demo entry point
```

---

## Concurrency

`ConsoleAppender` and `FileAppender` each guard their own `Write` with a
mutex. `handler/handler_test.go` fires 20 goroutines × 50 messages at one
`FileAppender` and checks the file afterward for exactly 1000 complete,
well-formed lines — the failure mode a missing lock produces is a garbled
line where two goroutines' output interleaved mid-write. Passes under
`go test -race`.

A second concurrency bug was found and fixed since the design report was
written: `GetLogger()` read the Singleton without synchronizing against
`InitLogger`'s `sync.Once`, which is a real, reproducible data race — see
`logger/logger_test.go` and DESIGN.md for the fix and the permanent
regression test.

---

## Open exercise

`formatter/formatter.go` has `PlainFormatter` fully implemented as the
reference. A second `Formatter` — `JSONFormatter` — is sketched as a `TODO`
in that file with the real trade-off (readable vs. machine-parseable) left
unimplemented on purpose. Wire it into any `LoggerBuilder.AddHandler(...)`
call in `main.go` once it's written — no other file needs to change.
