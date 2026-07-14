# Adapter Pattern — Design Document

## Goal
Make an existing, incompatible interface work with code that expects a different one — without modifying either side. This is the textbook Media Player example (`AudioPlayer` plays `.mp3` natively but needs to play `.vlc`/`.mp4` through a legacy `AdvancedMediaPlayer` it can't change) — one of the most recognizable Adapter prompts across LLD interview prep resources, so it's worth knowing this exact shape cold.

Single implementation, same scope decision as `strategy/` — Adapter doesn't have GoF-recognized variants the way Factory does. (There's technically "class adapter" via inheritance vs "object adapter" via composition in languages with classical inheritance — Go has no inheritance, so it only really has the object-adapter shape below. Worth knowing that distinction exists if it comes up, not worth building twice.)

---

## Why Adapter exists — and how it's different from Strategy

`strategy/` solved "many interchangeable algorithms, all designed together from the start to implement one interface." Adapter solves a different problem: **you have code that already exists, wasn't designed with your interface in mind, and you cannot change it** — because it's a third-party library, legacy code, or an external API. Adapter doesn't create new behavior; it translates calls from the interface your code expects into calls the existing code actually has.

```go
// What AudioPlayer's caller expects to call:
player.Play("vlc", "movie.vlc")

// What actually exists and can't be changed:
type AdvancedMediaPlayer interface {
    PlayVlc(fileName string)
    PlayMp4(fileName string)
}
```

`Play(audioType, fileName string)` and `PlayVlc(fileName string)` are simply different shapes — Adapter is the piece in between that makes the call on the left actually invoke the method on the right.

---

## Folder Plan / File Structure to Create

```
adapter/
├── DESIGN.md          ← this file
├── README.md          ← written after implementation + review
├── interface.go         — MediaPlayer (target) and AdvancedMediaPlayer (adaptee)
├── advanced_players.go   — VlcPlayer, Mp4Player (the existing, incompatible implementations)
├── media_adapter.go       — MediaAdapter (bridges MediaPlayer to AdvancedMediaPlayer)
├── audio_player.go         — AudioPlayer (the client-facing type)
└── main.go                  — demo entry point
```

Single `package main`, same convention as every other folder in this repo.

---

## The three roles

**Target** — the interface client code already expects:
```go
type MediaPlayer interface {
    Play(audioType, fileName string) error
}
```

**Adaptee** — the existing, incompatible interface you can't change:
```go
type AdvancedMediaPlayer interface {
    PlayVlc(fileName string)
    PlayMp4(fileName string)
}

type VlcPlayer struct{}
func (VlcPlayer) PlayVlc(fileName string) { /* actually plays it */ }
func (VlcPlayer) PlayMp4(fileName string) {} // doesn't support mp4 — no-op

type Mp4Player struct{}
func (Mp4Player) PlayVlc(fileName string) {} // doesn't support vlc — no-op
func (Mp4Player) PlayMp4(fileName string) { /* actually plays it */ }
```

**Adapter** — implements the Target interface, but internally delegates to an Adaptee:
```go
type MediaAdapter struct {
    advancedPlayer AdvancedMediaPlayer
}

func NewMediaAdapter(audioType string) (*MediaAdapter, error) {
    switch audioType {
    case "vlc":
        return &MediaAdapter{advancedPlayer: VlcPlayer{}}, nil
    case "mp4":
        return &MediaAdapter{advancedPlayer: Mp4Player{}}, nil
    default:
        return nil, fmt.Errorf("adapter does not support format: %s", audioType)
    }
}

func (a *MediaAdapter) Play(audioType, fileName string) error {
    switch audioType {
    case "vlc":
        a.advancedPlayer.PlayVlc(fileName)
    case "mp4":
        a.advancedPlayer.PlayMp4(fileName)
    default:
        return fmt.Errorf("adapter cannot play format: %s", audioType)
    }
    return nil
}
```

**Client** — `AudioPlayer`, which supports `.mp3` natively and reaches for `MediaAdapter` for anything it doesn't understand directly:
```go
type AudioPlayer struct{}

func (p *AudioPlayer) Play(audioType, fileName string) error {
    switch audioType {
    case "mp3":
        // native support, no adapter needed
        return nil
    case "vlc", "mp4":
        adapter, err := NewMediaAdapter(audioType)
        if err != nil {
            return err
        }
        return adapter.Play(audioType, fileName)
    default:
        return fmt.Errorf("unsupported format: %s", audioType)
    }
}
```

### Key invariants to verify
- `AudioPlayer.Play` never calls `PlayVlc`/`PlayMp4` directly — only `MediaAdapter` knows those methods exist
- `MediaAdapter` satisfies `MediaPlayer` — it's usable anywhere a `MediaPlayer` is expected, even though internally it's driven by a completely different interface shape
- `VlcPlayer`/`Mp4Player` are never modified — the whole point is bridging to *existing* code, not changing it
- An unsupported format (e.g. `"avi"`) returns a clear error from `AudioPlayer.Play`, not a panic or silent no-op

---

## SOLID Principles Applied

| Principle | How it applies here |
|---|---|
| **S** — Single Responsibility | `MediaAdapter` only translates calls; it contains no actual playback logic itself |
| **O** — Open/Closed | Adding a new advanced format (e.g. `.flac`) means adding a new adaptee type and one `case` in `MediaAdapter` — `AudioPlayer` itself never changes |
| **L** — Liskov Substitution | `MediaAdapter` is fully substitutable anywhere a `MediaPlayer` is expected — callers can't tell it's secretly delegating to something else |
| **I** — Interface Segregation | `MediaPlayer` exposes exactly one method — callers of `AudioPlayer` are never exposed to `PlayVlc`/`PlayMp4` |
| **D** — Dependency Inversion | `AudioPlayer` depends on the `MediaPlayer`-shaped `MediaAdapter`, not directly on `VlcPlayer`/`Mp4Player` |

---

## Common Pitfalls to Avoid

| Pitfall | Why it defeats the pattern |
|---|---|
| `AudioPlayer` calling `PlayVlc`/`PlayMp4` directly, bypassing `MediaAdapter` | Reintroduces the exact incompatibility Adapter exists to hide |
| Modifying `VlcPlayer`/`Mp4Player` to match `MediaPlayer` directly | Defeats the premise — Adapter exists specifically for code you *can't* modify (legacy, third-party, external) |
| `MediaAdapter` containing real playback logic instead of pure delegation | Adapter should translate calls, not reimplement behavior — that logic belongs in the adaptee |
| Silently ignoring an unsupported format instead of returning an error | Same invariant as every other pattern in this repo — fail loudly and clearly, not silently |

---

## Test Cases to Write

- `AudioPlayer.Play("mp3", ...)` succeeds without ever touching `MediaAdapter`
- `AudioPlayer.Play("vlc", ...)` succeeds via `MediaAdapter` → `VlcPlayer.PlayVlc`
- `AudioPlayer.Play("mp4", ...)` succeeds via `MediaAdapter` → `Mp4Player.PlayMp4`
- `AudioPlayer.Play("avi", ...)` returns a clear error
- `MediaAdapter` alone (without `AudioPlayer`) can be tested against the `MediaPlayer` interface directly

---

## When to Reach for Adapter

Use it when you need to make existing code work with an interface it wasn't written for — integrating a third-party SDK, supporting multiple external APIs behind one internal interface, or migrating off a legacy system incrementally without rewriting it all at once. Skip it when you control both sides and can simply change one interface to match the other — Adapter is specifically for when you *can't* do that.
