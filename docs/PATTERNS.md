# Patterns: how the common algorithms actually work

Each section explains one pattern the way you'd explain it in an interview:
the idea, a small worked example, the code shape in Go, and the mistakes that
usually break it. Problem IDs (P1, S5, D3, …) point at the practice problems in
`problems/`.

**Contents**
1. [How to think your way to a pattern](#1-how-to-think-your-way-to-a-pattern)
2. [Which pattern? Trigger phrases](#2-which-pattern-trigger-phrases)
3. [Hash map lookups](#3-hash-map-lookups)
4. [Sliding window](#4-sliding-window)
5. [Prefix sums + map](#5-prefix-sums--map)
6. [Binary search, and binary search on the answer](#6-binary-search-and-binary-search-on-the-answer)
7. [BFS / DFS with a visited set](#7-bfs--dfs-with-a-visited-set)
8. [Union-find](#8-union-find)
9. [Heaps (and how they differ from maps)](#9-heaps-and-how-they-differ-from-maps)
10. [Linked list + map: the LRU cache](#10-linked-list--map-the-lru-cache)
11. [Monotonic stack and deque](#11-monotonic-stack-and-deque)
12. [Dynamic programming](#12-dynamic-programming)
13. [Sort + sweep](#13-sort--sweep)
14. [Storing data for a time window](#14-storing-data-for-a-time-window)

---

## 1. How to think your way to a pattern

1. **Ask what your brute force is recomputing.** Every speedup is "remember
   something instead of recomputing it": a running sum instead of re-adding, a
   window instead of restarting, a map of earlier values instead of rescanning.
2. **Write the condition as an equation and solve for the unknown.**
   `a + b = target` → "have I seen `target − b`?" (P1). `current − earlier = k`
   → "have I seen `current − k`?" (P5). Same move, different disguise.
3. **Fix one end and look back for the other.** Loop over the *end* of a
   pair or subarray, and ask which earlier positions work with it. Then you
   only need a fast way to query the past.
4. **Say the invariant out loud**, one sentence true at every step: "the window
   has no repeats", "the answer is in `[lo, hi]`", "the map only holds earlier
   positions". If you can't say it, you don't understand the loop yet, and when
   you can, bugs become obvious.
5. **Trace a tiny input in a table before coding.** 4–5 elements, one row per
   step, one column per variable.
6. **Solve variants, not repeats.** Change one thing (longest instead of count,
   divisible instead of equal) and solve again. P10–P12 are variants of P5.
7. **Space your redos.** Cold again after 2 days, then after a week. If you can
   rebuild it from a one-sentence idea, it's yours.

## 2. Which pattern? Trigger phrases

| The problem says | Reach for |
|---|---|
| "have I seen…", pairs, duplicates, counts | hash map / set |
| longest / shortest contiguous window, values non-negative | sliding window |
| contiguous subarray sum or count, negatives allowed | prefix sums + map |
| sorted input, or "first / smallest X that works" | binary search (on the answer if needed) |
| groups, connected, reachable, islands | BFS / DFS, or union-find |
| top k, k-th, merge sorted, "next smallest" | heap |
| O(1) lookup **and** O(1) reorder | map + doubly linked list |
| "next greater / warmer", window max | monotonic stack / deque |
| min / max / count over overlapping choices; greedy fails | dynamic programming |
| intervals, sessions, schedules | sort + sweep |

---

## 3. Hash map lookups

**Idea:** trade memory for time. Instead of searching for a partner (O(n) each
time), remember what you've seen so each check is O(1).

```go
// P1 PairWithSum: O(n) time, O(n) space
seen := map[int]int{} // value -> first index
for j, v := range nums {
	if i, ok := seen[target-v]; ok {
		return i, j
	}
	if _, ok := seen[v]; !ok {
		seen[v] = j
	}
}
```

**Go details:** a missing key returns the zero value (`seen[x]` is 0 for an
int map), so counting with `m[k]++` needs no existence check. Map iteration
order is random on purpose. Maps are not safe for concurrent writes.

---

## 4. Sliding window

**Idea:** don't recompute each window from scratch. Add what enters on the
right, remove what leaves on the left. Each element enters once and leaves
once: O(n).

**Fixed size k:**
```go
sum := 0
for i := 0; i < k; i++ {
	sum += nums[i]
}
best := sum
for right := k; right < len(nums); right++ {
	sum += nums[right] - nums[right-k] // one in, one out
	best = max(best, sum)
}
```

**Variable size: grow right, move left to restore the rule.** P2, longest run
with no repeated byte:

```go
var last [256]int // 1 + index where each byte was last seen; 0 = never
best, left := 0, 0
for right := 0; right < len(s); right++ {
	c := s[right]
	left = max(left, last[c]) // jump past the previous copy, never backwards
	last[c] = right + 1
	best = max(best, right-left+1)
}
```

**Why it never rechecks the whole window:** the invariant is "everything in
`[left, right-1]` is already unique", so a new character can only break the
rule if it's already inside the window, and `last[c]` answers that in one
lookup.

Trace on `"abcabcbb"`:

| right | char | last seen (`last[c]`) | left becomes | window | best |
|---|---|---|---|---|---|
| 0 | a | never | 0 | `a` | 1 |
| 1 | b | never | 0 | `ab` | 2 |
| 2 | c | never | 0 | `abc` | 3 |
| 3 | a | 1 | **1** | `bca` | 3 |
| 4 | b | 2 | **2** | `cab` | 3 |
| 5 | c | 3 | **3** | `abc` | 3 |
| 6 | b | 5 | **5** | `cb` | 3 |
| 7 | b | 7 | **7** | `b` | 3 |

**Mistakes:**
- Window length is `right - left + 1`.
- `max(left, …)`: a repeat from *before* the window must not move `left`
  backwards (`"abba"`).
- Longest window: record the answer after fixing the window. Shortest window:
  record it inside the shrink loop.
- **Negative numbers break "shrink when the sum is too big"**: use prefix sums
  instead (next section).

---

## 5. Prefix sums + map

**Idea:** a running sum is like a car's odometer. The sum of any subarray is
the distance between two odometer readings: (reading at its end) − (reading
just before its start).

To count subarrays summing to `k` (P5): at each position, ask how many earlier
readings equal `sum − k`, because

```
current − earlier = k   →   earlier = current − k
```

```go
// P5 CountSubarraysWithSum: O(n) time, O(n) space
seen := map[int]int{0: 1} // reading -> how many positions had it
sum, out := 0, 0
for _, v := range nums {
	sum += v
	out += seen[sum-k] // earlier readings that make a subarray of exactly k
	seen[sum]++        // record this reading for later
}
```

**What the map stores:** each running-sum value seen so far → how many
positions showed it. A count, not an index, because several start points can
share a reading and each one is a different subarray.

**The `{0: 1}` seed** is the position before any element, whose running sum
is 0. It's a real position, seen once, and it's what counts subarrays starting
at index 0. (Alternatively, check `sum == k` explicitly, but not both.)

**Look up before you record**, so the current position can't pair with itself.

Trace on `[1, 2, 3, -3, 3]`, k = 3:

| element | running sum | need earlier | found | count so far |
|---|---|---|---|---|
| (start) | 0 | | | 0 |
| 1 | 1 | −2 | 0 | 0 |
| 2 | 3 | 0 | 1 (`[1,2]`) | 1 |
| 3 | 6 | 3 | 1 (`[3]`) | 2 |
| −3 | 3 | 0 | 1 (`[1,2,3,-3]`) | 3 |
| 3 | 6 | 3 | **2** (`[3,-3,3]`, `[3]`) | 5 |

**Variants (P10–P12):** change what the map stores.
- *Longest* subarray with sum k: store the **first index** of each running sum
  (seed `{0: -1}`), and measure `i − first[sum−k]`.
- Sum **divisible by k**: key by `sum % k` (normalized, since Go's `%` can be
  negative). Equal remainders bracket a divisible subarray.
- **Equal 0s and 1s**: count 0 as −1; equal counts means sum 0.

**A flipped version that also works:** store the reading a *future* position
needs (`want[sum + k]++`, seed `{k: 1}`) and count `want[sum]` on arrival.

---

## 6. Binary search, and binary search on the answer

**Idea:** if a yes/no check flips exactly once across a range
(`no no no YES YES`), you can find the flip by halving the range: O(log n).

```go
// P4 FirstBadBuild: the answer is always in [lo, hi]
lo, hi := 0, n // hi = n means "none are bad"
for lo < hi {
	mid := lo + (hi-lo)/2
	if isBad(mid) {
		hi = mid // mid might be the answer: keep it
	} else {
		lo = mid + 1 // mid is good, so it can't be: drop it
	}
}
return lo
```

**Why `lo + (hi-lo)/2`:**
- `hi - lo/2` is wrong (precedence: it's `hi - (lo/2)`).
- `(hi-lo)/2` is a distance, not a position; you have to add it to `lo`.
- `(lo+hi)/2` gives the same number but can overflow when both are huge (a
  real bug in Java's standard library for nine years). `hi - lo` can't.

**Why the updates aren't symmetric:** with `for lo < hi` and rounding down,
`mid` can equal `lo` but never `hi`. So `lo = mid` would loop forever when
`hi = lo + 1`; `lo = mid + 1` always makes progress.

### Binary search on the answer (S5)

When the question is "smallest X that works," search over **possible answers**
instead of indexes:
1. **Range:** the smallest and largest possible answers.
2. **Check:** a yes/no function that flips once across that range.
3. **Search:** the same loop as above, for the first "yes."

S5 as trucks: boxes `[7, 2, 5, 10, 8]` load in order into at most 3 trucks of
the same size. Smallest size that works? A truck can't be smaller than the
heaviest box (10) and never needs to exceed the total (32). For a guessed size,
load greedily and count trucks:

| lo | hi | try | load | trucks | ≤ 3? |
|---|---|---|---|---|---|
| 10 | 32 | 21 | `[7,2,5]` `[10,8]` | 2 | yes → `hi = 21` |
| 10 | 21 | 15 | `[7,2,5]` `[10]` `[8]` | 3 | yes → `hi = 15` |
| 10 | 15 | 12 | `[7,2]` `[5]` `[10]` `[8]` | 4 | no → `lo = 13` |
| 13 | 15 | 14 | `[7,2,5]` `[10]` `[8]` | 3 | yes → `hi = 14` |
| 13 | 14 | 13 | `[7,2]` `[5]` `[10]` `[8]` | 4 | no → `lo = 14` |

Answer: 14. **Before writing the loop, say which side of the range your check
returns true on.** If your helper is `wontFit` (true on the *left*), `true`
means `lo = mid + 1`, not `hi = mid`. Naming the helper positively (`fits`)
avoids that bug.

---

## 7. BFS / DFS with a visited set

**Idea:** to find everything connected to a starting point, explore outward
from it, marking what you've reached so you never process anything twice.

S6 with an adjacency list: each identifier maps to its direct neighbours. A
ring (connected group) is everything reachable by following links, not just
direct neighbours.

```go
visited := map[string]bool{} // ONE set, shared by every search
for id := range graph {
	if visited[id] {
		continue // already part of a group we found
	}
	groups++
	size := 0
	visited[id] = true
	queue := []string{id}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		size++
		for _, nb := range graph[cur] {
			if !visited[nb] {
				visited[nb] = true // mark when ADDING to the queue
				queue = append(queue, nb)
			}
		}
	}
	largest = max(largest, size)
}
```

The visited set does two jobs: inside one search it stops cycles
(`a → b → a → …`), and across the outer loop it stops a group being counted
twice. **Mistakes:** creating `visited` inside the outer loop; marking when
removing from the queue (then a node can be queued twice); forgetting the
starting node. **Cost:** O(V + E). Building the full closure ("every node's
list contains its whole group") is O(n²) memory; BFS just reads the lists.

DFS (recursion or a stack instead of a queue) gives the same groups; BFS is
the one to use when you need shortest paths in an unweighted graph.

---

## 8. Union-find

**Idea:** every element starts in its own group; each link merges two groups.
`find(x)` returns a group's representative; `union(a, b)` links two
representatives.

- **Path compression** (point nodes closer to the root during `find`) and
  **union by size** (attach the smaller tree under the larger) make each
  operation effectively O(1).
- At the end: groups = number of roots; largest = biggest root size.
- **Union-find vs BFS:** BFS needs the whole graph built first. Union-find can
  absorb links one at a time as they stream in, which suits online problems.

---

## 9. Heaps (and how they differ from maps)

| | Map | Heap |
|---|---|---|
| Question it answers | "what's stored under key X?" | "what's the smallest (or largest)?" |
| Find by key | O(1) | O(n) scan |
| Find the minimum | O(n) scan | O(1) peek |
| Insert | O(1) | O(log n) |
| Remove | O(1) by key | O(log n), the top |
| Ordered? | no | partly: every parent ≤ its children |

A heap is a tree stored in a slice: the children of index `i` are at `2i+1` and
`2i+2`, and the top (index 0) is always the minimum (or maximum). Many
problems use both: **the map gathers, the heap ranks** (D10 counts with a map,
then picks the top k with a heap).

**Min-heap vs max-heap** is only the direction of `Less`:
```go
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] } // smallest on top
func (h maxHeap) Less(i, j int) bool { return h[i] > h[j] } // largest on top
```

Use a min-heap when you repeatedly need "the next smallest": merging sorted
streams (S1), Dijkstra (D8), timers and scheduling, expiring items by time.

**Keeping the top k flips it:** put the item you'd **evict** on top.

| You want to keep | Use a | Because the top is |
|---|---|---|
| the k smallest (P6 closest servers) | max-heap | the largest of your k, first to go |
| the k largest (D10 most frequent) | min-heap | the smallest of your k, first to go |

```go
// P6 with a heap capped at k: O(n log k) time, O(k) space
h := &worstFirst{} // Less flipped: the server that ranks LAST is on top
for _, s := range servers {
	heap.Push(h, s)
	if h.Len() > k {
		heap.Pop(h) // drop the worst of the k+1
	}
}
// pop everything: worst comes out first, so fill the result from the back
```

### How `container/heap` works

You write five methods: `Len`, `Less`, `Swap` on the value, and `Push`/`Pop`
on a pointer, which only append to and remove from the **end** of the slice.
The package functions do the heap logic and call your methods:

```go
func Push(h Interface, x any) {
	h.Push(x)        // your Push: append
	up(h, h.Len()-1) // swap upward while the child is "less" than its parent
}

func Pop(h Interface) any {
	n := h.Len() - 1
	h.Swap(0, n)   // move the top to the end
	down(h, 0, n)  // fix the new top
	return h.Pop() // your Pop: remove the last item
}
```

- **Always call `heap.Push(h, x)` / `heap.Pop(h)`**, never `h.Push(x)`
  directly, which skips the reordering with no error.
- `heap.Init(h)` turns an unordered slice into a heap in O(n). Use it if you
  fill the slice directly first.
- `Pop` returns `any`, so you need a type assertion: `.(Event)`.

### k-way merge (S1)

The smallest remaining event is always at the front of one of the k sorted
streams, so keep only the k fronts in a min-heap. Each heap entry is a cursor
(stream index, position) so after a pop you know what to push next. O(n log k)
time, O(k) space, versus O(n log n) for concatenate-and-sort.

---

## 10. Linked list + map: the LRU cache

An LRU cache needs O(1) **find** (a map), O(1) **move to front** on access,
and O(1) **evict the oldest**.

**Why a slice of keys doesn't work:** finding a key's position is an O(n) scan,
and removing it from the middle shifts everything after it, O(n) again. If you
store indexes in the map to skip the scan, every shift makes those indexes
stale, so you rewrite the map instead.

**Why a doubly linked list does:** with a pointer to a node, you unlink it by
touching only its two neighbours, and relink it at the front. Nodes never move,
so **the map points at nodes**, and those pointers stay valid.

```go
type node struct {
	key, val   int
	prev, next *node
}
// map[int]*node, plus sentinel head and tail nodes so every real node always
// has two neighbours (no empty-list special cases).
func (c *LRU) unlink(n *node) { n.prev.next, n.next.prev = n.next, n.prev }
func (c *LRU) pushFront(n *node) {
	n.prev, n.next = c.head, c.head.next
	c.head.next.prev = n
	c.head.next = n
}
```

The node stores its own key so that evicting from the back can delete it from
the map. **General rule: a map can only point at things whose position never
changes.**

**Alternative: lazy deletion.** Keep a slice queue, append on every access with
a sequence number, store the latest number in the map, and skip stale entries
when evicting. O(1) amortized with contiguous memory, but the queue holds
duplicates and needs occasional compaction.

---

## 11. Monotonic stack and deque

**Idea:** keep only the candidates that could still matter, in sorted order;
anything dominated is thrown away immediately. Each element is pushed and
popped once: O(n).

- **Monotonic stack** (P8, "next warmer day"): a stack of indices still
  waiting for an answer. A new value resolves every smaller value on top.
- **Monotonic deque** (S2, window max): indices with decreasing values. Pop
  from the back while the new value is ≥ the back (they can never be the max
  again); pop from the front when it leaves the window. The front is the max.

---

## 12. Dynamic programming

**Idea:** if a problem breaks into smaller versions of itself, and those
smaller versions repeat, solve each one once and save the answer.

Two properties: **optimal substructure** (the best answer is built from best
answers to smaller problems) and **overlapping subproblems** (the same small
problem keeps coming up).

Example: ways to climb n stairs taking 1 or 2 steps. The last move came from
n−1 or n−2, so `ways(n) = ways(n-1) + ways(n-2)`. Naive recursion recomputes
the same values exponentially (O(2ⁿ)); saving them makes it O(n).

```go
dp := make([]int, n+1) // bottom-up: fill from the smallest case
dp[0], dp[1] = 1, 1
for i := 2; i <= n; i++ {
	dp[i] = dp[i-1] + dp[i-2]
}
```

**The recipe (say these before coding):**
1. **State:** what does `dp[i]` mean, in one sentence?
2. **Recurrence:** what was the last decision, and how does `dp[i]` follow
   from smaller states?
3. **Base cases:** the smallest states you know directly (watch 0).
4. **Order:** fill so everything `dp[i]` needs is already computed.
5. **Answer and impossible:** which cell, and how "can't be done" is
   represented so it never wins a min or max.

**Complexity = number of states × work per state.** P7 (coins, unlimited of
each denomination) and D9 (LCS) follow this recipe. When greedy fails (P7's
`[1, 3, 4]` for 6: greedy takes 4+1+1, the best is 3+3), think DP.

---

## 13. Sort + sweep

**Idea:** sorting puts related items next to each other, so one pass can
decide everything by comparing each item to the previous one.

- **Merge intervals (D7):** sort by start; extend the last merged interval
  while the next starts at or before its end.
- **Sessions (S7):** sort by (user, time); a new session when the user changes
  or the gap is too large.
- Cost: O(n log n) for the sort, O(n) for the sweep. Sort a copy if the input
  belongs to the caller.

---

## 14. Storing data for a time window

Which structure depends on three questions: do events arrive in time order? Do
you need every event or only a total? Do you need to find or remove a specific
item?

| Need | Structure | Cost |
|---|---|---|
| every event, arriving in order | slice used as a queue (append, pop the front) | O(1) amortized; memory grows with traffic |
| same, with a known hard cap | ring buffer (`(head + i) % cap`) | O(1); fixed memory, needs a "full" policy |
| only counts or sums | time buckets: `(second, count)` pairs or a ring of `window` slots | O(1); memory O(window) whatever the traffic |
| arbitrary time ranges | sorted slice + binary search to the edges | O(log n) to find, then O(k) to read |
| lookup by key + expiry | map + queue (S3) | O(1) amortized |
| out-of-order arrival | min-heap by time | O(log n) |
| min / max of the window | monotonic deque (S2) | O(1) amortized |

**Go gotcha with slice queues:** `q = q[1:]` doesn't free memory; the old array
(and anything it points to) stays alive until `append` reallocates. Clear
popped elements and compact occasionally in long-running code.

**Running totals:** keep a `total` in sync with the buckets (add on insert,
subtract on evict), and `Count` becomes O(1). Name the invariant:
`total == sum(buckets)`. That's what makes a running counter trustworthy.
