# Proxy Pattern — Low Level Design in Go

A caching proxy in front of an expensive data-fetching call — `CachingProxy` satisfies the exact same interface as `RealFetcher`, but avoids hitting the real, slow implementation whenever it can.

---

## What is Proxy?

Proxy provides a stand-in for another object that controls access to it — same interface in and out, but the proxy decides *whether* the real call actually happens.

---

## Proxy vs. Adapter vs. Decorator

All three "wrap" something, and this is one of the most common interview follow-ups once you've shown one of them:

| | Same interface as the wrapped thing? | Always forwards the call? | Purpose |
|---|:---:|:---:|---|
| **Adapter** ([`adapter/`](../adapter)) | ❌ — bridges two *different* interfaces | ✅ (translated) | Make incompatible code work together |
| **Decorator** | ✅ — same interface, in and out | ✅ always | *Add* behavior around the real call |
| **Proxy** (this folder) | ✅ — same interface, in and out | ❌ **not necessarily** | *Control access* to the real call |

The one-line version: **Decorator always calls through and adds something extra (logging, timing, formatting). Proxy might not call through at all.** A cache hit here returns without ever touching `RealFetcher` — that's the specific thing that makes this Proxy rather than Decorator, even though the code shape looks nearly identical to a decorator's.

---

## The shape

```go
type DataFetcher interface {
    Fetch(query string) string
}
```

**Real subject** — the expensive thing being protected:
```go
type RealFetcher struct{}

func (r *RealFetcher) Fetch(query string) string {
    fmt.Printf("hitting the real (slow) data source for %q...\n", query)
    return fmt.Sprintf("result for %q", query)
}
```

**Proxy** — same interface, but decides whether `RealFetcher` gets touched at all:
```go
type CachingProxy struct {
    RealFetcher *RealFetcher
    cache       map[string]string
}

func NewCachingProxy() *CachingProxy {
    return &CachingProxy{cache: make(map[string]string)}
}

func (p *CachingProxy) Fetch(query string) string {
    if cached, ok := p.cache[query]; ok {
        return cached // RealFetcher never touched on a cache hit
    }
    if p.RealFetcher == nil {
        p.RealFetcher = &RealFetcher{} // lazy — "virtual proxy": created on first real need
    }
    result := p.RealFetcher.Fetch(query)
    p.cache[query] = result
    return result
}
```

**Client** — depends only on `DataFetcher`, can't tell whether it's talking to the real thing or the proxy:
```go
var fetcher DataFetcher = NewCachingProxy()
fetcher.Fetch("users:42") // cache miss -> hits RealFetcher, caches result
fetcher.Fetch("users:42") // cache hit  -> RealFetcher never touched again
```

Running it prints the real-fetch line exactly once, even though `Fetch` is called twice with the same query:
```
hitting the real (slow) data source for "users:42"...
Cached value returning
```

---

## Two things this example demonstrates at once

**Virtual proxy** — `RealFetcher` isn't created in `NewCachingProxy()`. `p.RealFetcher` stays `nil` until the very first cache miss, deferring the expensive object's creation until it's actually needed.

**Caching proxy** — once a query has been fetched, every subsequent call for that same query is served from `p.cache` and never reaches `RealFetcher` again. Different queries are still cached independently — a hit on `"users:42"` doesn't affect `"users:43"`.

---

## Key Invariants Verified

1. `CachingProxy` satisfies `DataFetcher` — a caller cannot tell it apart from `RealFetcher` by type
2. `p.RealFetcher` is `nil` immediately after `NewCachingProxy()` — the real object isn't created until needed
3. The same query fetched twice only triggers `RealFetcher.Fetch` once
4. Different queries don't share cache entries

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** | `RealFetcher` only knows how to fetch; `CachingProxy` only knows caching + lazy creation |
| **O** | Changing the caching strategy (e.g. adding a TTL) only touches `CachingProxy` — `RealFetcher` and callers are untouched |
| **L** | Any `DataFetcher` — real or proxied — must honor the same contract: given a query, return a result |
| **I** | `DataFetcher` exposes exactly `Fetch` — no cache-management methods leak into the interface callers depend on |
| **D** | Callers depend on `DataFetcher`, never on `RealFetcher` or `CachingProxy` concretely |

---

## When to Reach for Proxy

Use it to control access to an expensive, remote, or sensitive object — deferring its creation (virtual proxy, this example), avoiding repeated work (caching proxy, also this example), checking permissions before a call goes through (protection proxy), or hiding that an object lives on another process/machine (remote proxy) — all without the caller's code changing. Skip it when you always want the call to go through and just want to add behavior around it — that's Decorator, not Proxy.

---

## References
- [Proxy Pattern — Refactoring Guru](https://refactoring.guru/design-patterns/proxy)
