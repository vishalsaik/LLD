# HashMap — Low Level Design in Go

A from-scratch implementation of a **HashMap** (Hash Table) data structure in Go, designed to understand the internals of how Go's own `map` works under the hood.

---

## What is a HashMap?

A HashMap is a key-value store that uses a **hash function** to map keys to bucket indices, enabling average O(1) read and write operations. It is one of the most widely used data structures, powering Go's built-in `map`, Java's `HashMap`, Python's `dict`, and more.

---

## Core Concepts

### 1. Hashing
A hash function converts a key (e.g., a string) into an integer index that determines which **bucket** stores the key-value pair.

```
index = hash(key) % numBuckets
```

Go's runtime uses a randomized hash seed per map to prevent **hash-flooding DoS attacks**.

### 2. Buckets
The backing array is divided into **buckets**. Go's internal `hmap` stores exactly **8 key-value pairs per bucket** (called `bmap`). To quickly skip non-matching slots, the top 8 bits of the hash (`tophash`) are stored alongside keys.

```
Bucket layout:
[ tophash[0..7] | key[0..7] | value[0..7] | overflow* ]
```

### 3. Collision Resolution — Chaining
When two keys hash to the same bucket, they **chain** via overflow buckets. This is Go's chosen strategy (separate chaining), unlike open addressing used in some other implementations.

### 4. Load Factor & Resizing
- **Load factor** = total entries / number of buckets
- Go triggers a **resize at load factor > 6.5**
- On resize, the bucket count **doubles** (always a power of 2)
- Rehashing happens **incrementally** (a few buckets per write) to avoid latency spikes

```
numBuckets = 2^B   (B is stored in hmap)
bucketIndex = hash(key) & (numBuckets - 1)  // bitwise AND, faster than modulo
```

---

## Data Structure Design

```go
type Entry[K comparable, V any] struct {
    key   K
    value V
    next  *Entry[K, V]  // chaining for collision resolution
}

type HashMap[K comparable, V any] struct {
    buckets  []*Entry[K, V]
    size     int     // number of stored entries
    capacity int     // number of buckets (always power of 2)
}
```

---

## Operations & Time Complexity

| Operation | Average | Worst Case |
|-----------|---------|------------|
| `Put(key, value)` | O(1) | O(n) — all keys collide |
| `Get(key)` | O(1) | O(n) |
| `Delete(key)` | O(1) | O(n) |
| `Resize` | O(n) | O(n) |
| `Contains(key)` | O(1) | O(n) |

Space complexity: **O(n)** where n is the number of stored entries.

---

## Key Implementation Details

### Put (Insert/Update)
1. Compute `hash(key)` → derive bucket index
2. Walk the chain at that bucket
3. If key exists → update value
4. Else → prepend new `Entry` to the chain
5. Increment `size`; if `loadFactor > threshold` → **resize**

### Get (Lookup)
1. Compute bucket index from key hash
2. Walk the chain comparing keys
3. Return value if found, zero-value + false if not

### Delete
1. Compute bucket index
2. Walk the chain; unlink the matching node
3. Decrement `size`

### Resize (Rehash)
1. Double `capacity`
2. Allocate new bucket array
3. Re-insert every existing entry into new buckets

---

## Pitfalls & Design Choices

| Concern | Decision |
|---------|----------|
| Hash collisions | Separate chaining via linked list |
| Resize trigger | Load factor threshold (typically 0.75) |
| Key type constraint | `comparable` generic constraint in Go |
| Concurrency | Not thread-safe (add `sync.RWMutex` for concurrent use) |
| Initial capacity | Power of 2 for fast bitwise bucket selection |

---

## Go's Internal `hmap` vs This Implementation

| Feature | Go runtime `map` | This LLD |
|---------|-----------------|----------|
| Bucket size | 8 entries per bucket | 1 entry per node (linked) |
| Tophash optimization | Yes (skip full key compare) | No |
| Incremental rehash | Yes | Full rehash |
| Hash seed | Randomized (DoS protection) | Fixed/simple |
| Generics | No (uses `unsafe` pointer tricks) | Yes (`[K comparable, V any]`) |

---

## Example Usage

```go
hm := NewHashMap[string, int](16)

hm.Put("apple", 1)
hm.Put("banana", 2)
hm.Put("cherry", 3)

val, ok := hm.Get("banana") // 2, true
hm.Delete("apple")
fmt.Println(hm.Size())      // 2
```

---

## References
- [Go Maps Deep Dive — DEV Community](https://dev.to/arshiargh/go-maps-deep-dive-part-0-understanding-the-basics-3pjc)
- [How the Go runtime implements maps efficiently — Dave Cheney](https://dave.cheney.net/2018/05/29/how-the-go-runtime-implements-maps-efficiently-without-generics)
- [Internals of Map in Golang — Medium](https://phati-sawant.medium.com/internals-of-map-in-golang-33db6e25b3f8)
- [Hash Tables Implementation in Go — Medium](https://medium.com/kalamsilicon/hash-tables-implementation-in-go-48c165c54553)
- [Understanding HashMap's: A Simple Implementation in Go — Epigra](https://epigra.com/en/blog/understanding-hash-maps-a-simple-implementation-in-go)
