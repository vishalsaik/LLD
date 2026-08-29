# Proxy Pattern — Design Document

## Goal
Implement a caching proxy in front of an expensive data-fetching call — `CachingProxy` satisfies the exact same interface as `RealDataFetcher`, but avoids hitting the real, slow implementation whenever it can. This combines two of the most commonly cited Proxy flavors (virtual proxy — lazy instantiation, and caching proxy — avoid repeated expensive work) into one example, since both come up regularly in interview prep.

Single implementation, same scope decision as the last few patterns.

---

## Proxy vs. Adapter vs. Decorator — the distinction that actually matters

These three patterns all "wrap" something, and interviewers love asking how they differ. The honest answer:

| | Same interface as the wrapped thing? | Always forwards the call? | Purpose |
|---|:---:|:---:|---|
| **Adapter** | ❌ — bridges two *different* interfaces | ✅ (translated) | Make incompatible code work together |
| **Decorator** | ✅ — same interface, in and out | ✅ always | *Add* behavior around the real call |
| **Proxy** | ✅ — same interface, in and out | ❌ **not necessarily** | *Control access* to the real call |

The one-line version: **Decorator always calls through and adds something extra on top (logging, timing, formatting). Proxy might not call through at all** — a cache hit returns without ever touching the real object, an access-control proxy might reject the call outright, a virtual proxy might not have even *created* the real object yet. That "might skip the real call entirely" is the specific thing that makes something a Proxy rather than a Decorator, even though the code shape looks nearly identical.

---

## Folder Plan / File Structure to Create

```
proxy/
├── DESIGN.md          ← this file
├── README.md          ← written after implementation + review
├── interface.go         — DataFetcher
├── real_fetcher.go        — RealDataFetcher (the expensive, real implementation)
├── caching_proxy.go        — CachingProxy
└── main.go                  — demo entry point
```

Single `package main`, same convention as every other folder in this repo.

---

## The shape

```go
type DataFetcher interface {
    Fetch(query string) string
}
```

**Real subject** — the expensive thing being protected:

```go
type RealDataFetcher struct{}

func (r *RealDataFetcher) Fetch(query string) string {
    fmt.Printf("hitting the real (slow) data source for %q...\n", query)
    return fmt.Sprintf("result for %q", query)
}
```

**Proxy** — same interface, but controls whether `RealDataFetcher` ever gets touched:

```go
type CachingProxy struct {
    real  *RealDataFetcher
    cache map[string]string
}

func NewCachingProxy() *CachingProxy {
    return &CachingProxy{cache: make(map[string]string)}
}

func (p *CachingProxy) Fetch(query string) string {
    if cached, ok := p.cache[query]; ok {
        return cached // real fetcher never touched on a cache hit
    }
    if p.real == nil {
        p.real = &RealDataFetcher{} // lazy — "virtual proxy": created on first real need
    }
    result := p.real.Fetch(query)
    p.cache[query] = result
    return result
}
```

**Client** — depends only on `DataFetcher`, can't tell whether it's talking to the real thing or the proxy:

```go
var fetcher DataFetcher = NewCachingProxy()
fetcher.Fetch("users:42") // cache miss -> hits RealDataFetcher, caches result
fetcher.Fetch("users:42") // cache hit -> RealDataFetcher never touched
```

### Key invariants to verify
- `CachingProxy` satisfies `DataFetcher` — a caller cannot tell it apart from `RealDataFetcher` by type
- `RealDataFetcher` is not instantiated until the first actual cache miss — verify `p.real` is `nil` immediately after `NewCachingProxy()`
- The *same* query fetched twice only prints "hitting the real (slow) data source" **once** — the second call must be served entirely from `p.cache`
- Different queries are cached independently — fetching `"users:42"` doesn't produce a cache hit for `"users:43"`

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** — Single Responsibility | `RealDataFetcher` only knows how to fetch; `CachingProxy` only knows caching + lazy creation, not fetching logic itself |
| **O** — Open/Closed | Swapping caching strategy (e.g., add a TTL) means changing `CachingProxy` alone — `RealDataFetcher` and callers are untouched |
| **L** — Liskov Substitution | Any `DataFetcher` — real or proxied — must honor the same contract: given a query, return a result, consistently |
| **I** — Interface Segregation | `DataFetcher` exposes exactly `Fetch` — no cache-management methods leak into the interface callers depend on |
| **D** — Dependency Inversion | Callers depend on `DataFetcher`, never on `RealDataFetcher` or `CachingProxy` concretely |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| Instantiating `RealDataFetcher` eagerly in `NewCachingProxy()` | Throws away the lazy/virtual-proxy benefit — the whole point is deferring the expensive creation until actually needed |
| `CachingProxy` exposing extra methods (`ClearCache()`, etc.) directly on `DataFetcher` | Leaks proxy-specific concerns into the interface callers depend on — keep those on the concrete `*CachingProxy` type instead, accessed only where needed |
| Caching the *error* case the same as a success (if `Fetch` could fail) | A transient failure would get permanently and incorrectly cached |
| Calling this a Decorator | If it can skip the real call entirely (cache hit, access denied), it's controlling access — that's Proxy, not Decorator, regardless of how similar the code looks |

---

## Test Cases to Write

- First `Fetch("q1")` call triggers `RealDataFetcher.Fetch` and returns its result
- Second `Fetch("q1")` call with the same query does **not** trigger `RealDataFetcher.Fetch` again
- `Fetch("q2")` after `Fetch("q1")` still triggers `RealDataFetcher.Fetch` — different queries aren't conflated
- `p.real` is `nil` right after construction, non-nil only after the first cache miss

---

## When to Reach for Proxy

Use it when you need to control access to an expensive, remote, or sensitive object — deferring its creation (virtual proxy), avoiding repeated work (caching proxy), checking permissions before allowing a call through (protection proxy), or hiding that an object lives on another process/machine (remote proxy) — all without the caller's code changing at all. Skip it when you always want the call to go through and just want to add behavior around it — that's Decorator, not Proxy.
