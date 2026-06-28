# Heap — Low Level Design in Go

A from-scratch implementation of a **Heap** (Binary Heap) data structure in Go, covering both **Min-Heap** and **Max-Heap** variants without relying on `container/heap`.

---

## What is a Heap?

A **heap** is a complete binary tree that satisfies the **heap property**:
- **Min-Heap**: every parent node ≤ its children → root holds the **minimum** element
- **Max-Heap**: every parent node ≥ its children → root holds the **maximum** element

Heaps are the backbone of **Priority Queues**, **Heap Sort**, **Dijkstra's shortest path**, and **Top-K problems**.

---

## Core Concepts

### 1. Complete Binary Tree
A heap is always a **complete binary tree** — all levels are fully filled except possibly the last, which is filled left to right. This property allows efficient **array representation**.

### 2. Array Representation (No Pointers Needed)
The entire tree is stored in a flat array using simple index arithmetic:

```
For node at index i:
  Parent     → (i - 1) / 2
  Left child → 2*i + 1
  Right child→ 2*i + 2
```

This makes heaps **cache-friendly** — no pointer chasing, contiguous memory layout.

```
Tree view:         Array view:
      1            [1, 3, 2, 7, 4, 5, 6]
     / \
    3   2
   / \ / \
  7  4 5  6
```

### 3. Heap Property
- **Min-Heap**: `heap[parent] <= heap[child]` for all nodes
- **Max-Heap**: `heap[parent] >= heap[child]` for all nodes

---

## Data Structure Design

```go
type Heap[T any] struct {
    data    []T
    compare func(a, b T) bool  // returns true if a should be above b
}

// Min-Heap comparator: func(a, b int) bool { return a < b }
// Max-Heap comparator: func(a, b int) bool { return a > b }
```

Using a comparator function makes the heap **generic** — works for any orderable type (int, float64, custom structs with priority field).

---

## Operations & Time Complexity

| Operation | Time | Description |
|-----------|------|-------------|
| `Push(val)` | O(log n) | Insert and sift up |
| `Pop()` | O(log n) | Remove root and sift down |
| `Peek()` | O(1) | Read root without removing |
| `Heapify(arr)` | O(n) | Build heap from unsorted array |
| `Size()` | O(1) | Return element count |

Space complexity: **O(n)**

> **Key insight**: `Heapify` is O(n), not O(n log n) — most nodes are near the leaves and only travel a short distance during sift-down.

---

## Key Operations Explained

### Push (Sift Up)
1. Append the new element to the end of the array
2. Compare it with its parent: `(i-1)/2`
3. If heap property is violated → swap with parent
4. Repeat until root or property is satisfied

```
Insert 1 into [2, 4, 3]:
→ [2, 4, 3, 1]      append at end (index 3)
→ parent = (3-1)/2 = 1 → arr[1]=4 > 1, swap
→ [2, 1, 3, 4]      at index 1
→ parent = (1-1)/2 = 0 → arr[0]=2 > 1, swap
→ [1, 2, 3, 4]      ✓ heap property restored
```

### Pop (Sift Down)
1. Swap root with the last element
2. Remove last element (was root)
3. Sift down: compare root with its smaller (min-heap) child
4. Swap if violated; repeat down the tree

```
Pop from [1, 2, 3, 4]:
→ swap root with last: [4, 2, 3, 1]
→ remove last: [4, 2, 3], result = 1
→ sift down index 0: children are 2(idx1), 3(idx2)
→ smallest child = 2, swap: [2, 4, 3] ✓
```

### Heapify (Build from Array)
Start from the last non-leaf node `(n/2 - 1)` and sift down each node:

```go
for i := (len(data)/2 - 1); i >= 0; i-- {
    siftDown(i)
}
```

---

## Heap vs Other Data Structures

| Structure | Insert | Find Min/Max | Delete Min/Max |
|-----------|--------|-------------|----------------|
| Heap | O(log n) | **O(1)** | O(log n) |
| Sorted Array | O(n) | O(1) | O(n) |
| BST (balanced) | O(log n) | O(log n) | O(log n) |
| Unsorted Array | O(1) | O(n) | O(n) |

---

## Go Standard Library: `container/heap`

Go's standard library provides `container/heap` requiring you to implement the `heap.Interface`:

```go
type Interface interface {
    sort.Interface          // Len, Less, Swap
    Push(x any)
    Pop() any
}
```

This LLD implements heap **from scratch** without this interface, for full understanding of the internals.

---

## Common Use Cases

| Use Case | Heap Type |
|----------|-----------|
| Priority Queue | Min or Max Heap |
| Dijkstra's Algorithm | Min-Heap |
| Heap Sort | Max-Heap |
| Top-K largest elements | Min-Heap of size K |
| Top-K smallest elements | Max-Heap of size K |
| Median of a stream | Min-Heap + Max-Heap |

---

## Example Usage

```go
// Min-Heap of integers
h := NewHeap[int](func(a, b int) bool { return a < b })

h.Push(5)
h.Push(1)
h.Push(3)

fmt.Println(h.Peek())  // 1  (minimum)
fmt.Println(h.Pop())   // 1
fmt.Println(h.Pop())   // 3
fmt.Println(h.Size())  // 1
```

---

## References
- [heap package — Go Packages (pkg.go.dev)](https://pkg.go.dev/container/heap)
- [Golang - Implementing Heap Data Structure — Soham Kamani](https://www.sohamkamani.com/golang/heap/)
- [Build a Heap from Scratch in Go — Medium](https://medium.com/@deepak191093/build-a-heap-from-scratch-in-go-min-heap-max-heap-heap-sort-explained-7e8e958e004b)
- [Why Are Golang Heaps So Complicated — DoltHub Blog](https://www.dolthub.com/blog/2023-12-01-why-are-go-heaps-confusing/)
- [Min Heaps in Go — The Startup / Medium](https://medium.com/swlh/min-heaps-in-go-golang-fb3d9666c03f)
- [Data Structures in Go: Heap — fodor.org](https://fodor.org/blog/go-heap/)
