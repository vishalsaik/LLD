# Singleton Pattern — Low Level Design in Go

Four progressively-better implementations of the **Singleton** pattern in Go, built to understand not just *what* the pattern is, but *why* the naive version breaks under concurrency and what each fix actually buys you.

---

## What is a Singleton?

A Singleton ensures a type has **only one instance** for the lifetime of the program, and gives every caller a single, shared access point to it (`GetInstance()`, `GetLogger()`, etc.).

It's used for things that must stay consistent app-wide and are expensive or wrong to duplicate — a config manager, a logger, a database connection pool, a cache.

The tricky part isn't creating one instance — it's guaranteeing **only one** gets created even when many goroutines ask for it at the exact same time. That's what these four examples build up to.

---

## Folder Guide (read in this order)

| Folder | Demonstrates | Thread-safe? |
|--------|--------------|:---:|
| [`naive/`](./naive) | The bug: `if instance == nil` with no synchronization | ❌ |
| [`sync-once/`](./sync-once) | The idiomatic Go fix: `sync.Once` | ✅ |
| [`mutex/`](./mutex) | The manual fix: double-checked locking with `sync.Mutex` | ✅ |
| [`goroutines-demo/`](./goroutines-demo) | Proof: stress-test both versions with 100 concurrent goroutines | — |

Run each with `go run main.go` from inside its folder.

---

## Core Concepts

### 1. The race condition in the naive version

```go
func GetNaiveDB() *NaiveDB {
    if naiveDB == nil {          // ← two goroutines can both see this as true
        naiveDB = &NaiveDB{...}  // ← both allocate → two different instances
    }
    return naiveDB
}
```

Without synchronization, the Go memory model gives **no guarantee** about what one goroutine sees of another's writes. Two goroutines can both read `naiveDB == nil` before either has written to it, so both allocate — you silently end up with two distinct `*NaiveDB` pointers instead of one. Some callers hold a reference to the first, some to the second, and they drift out of sync.

This isn't purely about nanosecond-exact timing — it's the *absence of a happens-before relationship* between the read and the write. That's what makes it a **data race**, and why the outcome is nondeterministic: the same program can print `true` nine times and `false` on the tenth run, depending on how the scheduler interleaves goroutines.

### 2. `sync.Once` — the idiomatic fix

```go
var once sync.Once

func GetInstance() *ConfigManager {
    once.Do(func() {
        instance = &ConfigManager{...}
    })
    return instance
}
```

`once.Do(f)` guarantees:
- `f` runs **exactly once**, no matter how many goroutines call `Do` concurrently
- Every other goroutine that calls `Do` while `f` is running **blocks** until it finishes — it does not race ahead and run `f` itself
- Once `f` has run, every future call takes a cheap atomic fast-path — no locking overhead
- Critically, it establishes the happens-before edge the naive version was missing: any goroutine that sees "done" also sees the *fully initialized* struct `f` built, never a half-written one

This is why `sync.Once` is preferred over hand-rolled locking in Go — the correctness reasoning is baked into the standard library instead of left to you.

### 3. Double-checked locking — the manual equivalent

```go
func GetLogger() *Logger {
    if loggerInstance != nil {        // fast path: no lock needed once initialized
        return loggerInstance
    }
    mu.Lock()
    defer mu.Unlock()
    if loggerInstance == nil {        // re-check: another goroutine may have
        loggerInstance = &Logger{...} // won the race to this point first
    }
    return loggerInstance
}
```

Why check `nil` **twice**? The first check is a fast path to avoid locking on every call once the singleton already exists. But between that check and acquiring the lock, another goroutine may have already created the instance — so it must be re-checked *inside* the lock before creating anything. Skip either check and you either pay for a lock on every call (slow) or reintroduce the original race (broken).

`sync.Once` does this same double-check internally — this version just makes the mechanics explicit.

### 4. Proving it with real concurrency

`goroutines-demo/main.go` launches 100 real goroutines against both the naive and the `sync.Once` versions and checks whether every goroutine got back the identical pointer:

```go
for i := 0; i < n; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()           // must be inside the goroutine —
        results[i] = GetNaiveDB() // deferring outside it never fires until
    }(i)                          // the parent returns, which deadlocks
}
wg.Wait()
```

Two things worth internalizing from building this demo:
- `wg.Add(1)` must be called once per goroutine you're about to launch, and `defer wg.Done()` must live **inside** that goroutine's closure — deferring it in the parent function instead means it only fires when the parent returns, which can never happen before `wg.Wait()` unblocks. That's a deadlock, not a race.
- A mutex wrapped around the call you're trying to race is self-defeating — it forces goroutines to take turns, which makes it *impossible* for the naive race to ever manifest. The stress test needs raw, unsynchronized concurrent access.

Running it repeatedly shows the nondeterminism directly: `[once]` prints `true` on every run; `[naive]` mostly prints `true` too (you got lucky with scheduling) but will occasionally print `false` — a run where the race actually bit.

---

## Detecting the race with `-race`

```
go run -race main.go
```

`-race` doesn't rely on getting an unlucky scheduling run to catch the bug — it instruments every memory access and flags any unsynchronized concurrent read/write to the same location, even on a run where the printed output happens to look correct:

```
WARNING: DATA RACE
Read at 0x...040 by goroutine 7:
  main.GetNaiveDB()   main.go:15   (if naiveDB == nil)
Previous write at 0x...040 by goroutine 8:
  main.GetNaiveDB()   main.go:16   (naiveDB = &NaiveDB{...})
```

> **Windows + Git Bash note:** `-race` requires `cgo`, which shells out to a C compiler. If you hit `cgo.exe: exit status 2` with no other detail, it's usually Git Bash/MSYS mangling the Windows-style paths passed to `gcc` — run the same command from PowerShell instead.

---

## Comparison

| Approach | Thread-safe? | Overhead after init | Complexity |
|---|:---:|---|---|
| Bare global var (`naive/`) | ❌ | none | trivial, but wrong |
| `sync.Once` (`sync-once/`) | ✅ | one atomic read | lowest — idiomatic Go |
| Double-checked `sync.Mutex` (`mutex/`) | ✅ | one pointer read (fast path) | higher — manual reasoning required |
| `init()` at package load | ✅ | none | only works for eager (not lazy) init |

**Default to `sync.Once`** unless you specifically need lazy initialization with more control over the locking (e.g., resettable singletons for tests), in which case double-checked locking gives you that at the cost of writing the correctness proof yourself.

---

## Key Invariants Verified by These Examples

1. `GetInstance()` (or equivalent) returns the **same pointer** on every call
2. Fields mutated through one reference are visible through every other reference
3. Safe under real concurrent access — no data race (`go run -race`)
4. The naive version violates #1 and #3 under load; `sync.Once` and the mutex version satisfy both

---

## References
- [sync.Once — Go Packages](https://pkg.go.dev/sync#Once)
- [The Go Memory Model](https://go.dev/ref/mem)
- [Go Data Race Detector](https://go.dev/doc/articles/race_detector)
- [Double-Checked Locking is Fixed In Go — Dave Cheney](https://dave.cheney.net/2014/06/27/ice-cream-makers-and-data-races)
