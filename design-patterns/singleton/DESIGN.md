# Singleton Pattern

## Intent
Ensure a class (or in Go, a package) has **only one instance**, and provide a global access point to it.

## When to use
- Shared resource that must be consistent across the whole app (config, logger, DB connection pool, cache)
- You want to prevent accidental creation of multiple instances

## Go-specific approach

| Approach | Thread-safe? | Notes |
|---|---|---|
| Bare global var | No | Only safe in single-goroutine programs |
| `if instance == nil` check | No | Race condition under concurrent access |
| `sync.Once` | **Yes** | Idiomatic Go — runs init exactly once |
| `init()` function | Yes | Eager init — runs at package load time |

## Structure

```
singleton/
  singleton.go   ← singleton struct + GetInstance() + main example
```

## Key invariants to verify
1. `GetInstance()` returns the **same pointer** on every call
2. Fields mutated through one reference are visible through another
3. Safe to call concurrently (no data race — run with `go test -race`)
