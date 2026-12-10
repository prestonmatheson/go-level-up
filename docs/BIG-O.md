# Big-O notation

![Growth of common complexity classes](big-o-growth.png)

Big-O describes **how cost grows as input grows**, ignoring constants. It
answers "what happens at 10x the data?", not "how many milliseconds?".

| Class | Name | At n = 1,000 | At 10x the input | Typical Go example |
|---|---|---|---|---|
| O(1) | constant | 1 | same | map lookup, slice index, push/pop at a queue's ends, LRU get/put |
| O(log n) | logarithmic | ~10 | +3 or so | binary search (`sort.Search`), heap push/pop, balanced tree / B-tree index |
| O(n) | linear | 1,000 | 10x | one pass over a slice, sliding window, BFS over a graph (V + E), building a map |
| O(n log n) | linearithmic | ~10,000 | a bit over 10x | sorting (`slices.Sort`), n heap operations, k-way merge (n log k) |
| O(n²) | quadratic | 1,000,000 | 100x | nested loops comparing every pair, removing from the middle of a slice inside a loop |
| O(2^n) | exponential | ~10^301 | astronomically worse | trying every subset; naive recursion without memoization |

## Rules for working it out
- **Sequential steps add, keep the biggest**: sort (n log n) then one pass (n)
  is O(n log n).
- **Nested steps multiply**: a loop over n that does a binary search inside is
  O(n log n); a loop inside a loop is O(n²).
- **Drop constants and smaller terms**: 3n + 50 is O(n). Two passes is still
  O(n).
- **Name your variables**: "O(n + m)" or "O(n log k)" for k-way merge is more
  precise than squashing everything into n.
- **Halving each step means log n**: binary search, heaps, balanced trees.
- **Amortized** means the average over many operations: `append` is O(1)
  amortized even though an occasional grow copies everything; the Deduper's
  (S3) eviction is O(1) amortized because each item is evicted once.
- **Space counts too**: say memory separately. Recursion uses stack space
  (depth); a visited set is O(V).

## Hidden costs in Go that change the class
- Removing from the middle or front of a slice by copying: O(n) each time.
- `strings` concatenation in a loop with `+`: O(n²) total; use
  `strings.Builder`.
- Searching a slice for a key (`slices.Contains`): O(n); a map makes it O(1).
- Sorting inside a loop: O(n · n log n).
- `container/list`: O(1) moves, but poor cache locality; for plain iteration a
  slice is faster in practice despite the same Big-O.

## What to say in an interview
"Brute force is O(n²) because it compares every pair. With a map it's O(n)
time and O(n) extra memory. I'd trade the memory unless n is tiny or memory is
the constraint."

---

## What O(log n) looks like

An operation is O(log n) when **each step throws away a constant fraction of
what's left**, usually half. Ask: how many times can I halve n before I reach 1?

| n | Halvings to reach 1 |
|---|---|
| 16 | 4 |
| 1,000 | ~10 |
| 1,000,000 | ~20 |
| 1,000,000,000 | ~30 |

Multiplying the data by 1,000 adds about 10 steps, which is why the log n curve
almost flattens. Examples: binary search (P4, S5), heap push/pop (a heap is a
tree about log n levels tall), and database B-tree indexes (a billion rows is
only 3–4 levels deep).

**Spotting it in code:** the remaining work is halved each loop (`lo`/`hi`
closing in, `n /= 2`, `i *= 2`), or you walk down one path of a balanced tree.
If the work shrinks by a fixed amount instead (`n -= 1`), it's O(n).

## Why sorting can't beat O(n log n)

For sorting **by comparing elements** (what general-purpose sorts do):
1. n distinct items can be in any of **n!** orders, and the sort must work out
   which one it was given.
2. Each comparison is a yes/no question, so at best it halves the remaining
   possibilities.
3. You need at least **log₂(n!)** comparisons, and log₂(n!) grows like
   **n log n**.

At n = 1,000 the floor is log₂(1000!) ≈ 8,530 comparisons, against
n·log₂ n ≈ 9,970. Real sorts sit close to it.

**Exceptions:** sorts that don't compare. Counting sort is O(n + k) for
integers in a range of size k; radix sort is O(d·n) for d-digit keys.

**The better interview point: you often don't need a full sort.**

| You actually need | Use | Cost |
|---|---|---|
| Top k items | heap of size k | O(n log k) |
| The median, or the k-th item | quickselect | O(n) average |
| Is x present? | map | O(1) per lookup |
| Merge already-sorted streams | k-way merge with a heap | O(n log k) |

## When does the better Big-O actually win?

Set the two costs equal: `a · n` (linear, a = cost per step) vs
`b · log₂ n` (binary search). The crossover is where `n = (b/a) · log₂ n`.

- **Equal step costs** (each step is an expensive call, like running a build
  or a network request): binary search wins from about n = 4–8.
- **Unequal step costs** (searching a small slice in memory): a linear scan is
  cache-friendly and predictable, binary search jumps around. If a binary step
  costs 5× a linear one, the crossover is n ≈ 22; at 10×, n ≈ 59. That's why
  some libraries scan small arrays linearly.
- **When it matters, measure:** `go test -bench . -benchmem`.

---

## Every problem in this repo, at a glance

The target time and space for each problem. Say these out loud before coding.

### Patterns (`problems/patterns`)
| # | Problem | Time | Space |
|---|---|---|---|
| P1 | PairWithSum | O(n) | O(n) |
| P2 | LongestUniqueRun | O(n) | O(1) (256-entry table) |
| P3 | CountRegions | O(rows·cols) | O(rows·cols) |
| P4 | FirstBadBuild | O(log n) calls | O(1) |
| P5 | CountSubarraysWithSum | O(n) | O(n) |
| P6 | KClosestServers | O(n log n) sort, or O(n log k) heap | O(n), or O(k) |
| P7 | MinCoins | O(amount · coins) | O(amount) |
| P8 | DaysUntilWarmer | O(n) | O(n) |
| P9 | MaxSubarraySum | O(n) | O(1) |
| P10 | LongestSubarrayWithSum | O(n) | O(n) |
| P11 | CountDivisibleSubarrays | O(n) | O(k) |
| P12 | LongestBalanced | O(n) | O(n) |

### Streams (`problems/streams`)
| # | Problem | Time | Space |
|---|---|---|---|
| S1 | MergeStreams | O(n log k) | O(k) beyond the output |
| S2 | RollingMax | O(n) | O(k) |
| S3 | Deduper | O(1) amortized per call | O(IDs within the window) |
| S4 | JitterBuffer | O(1) amortized per push; O(maxBuffered) on overflow | O(maxBuffered) |
| S5 | MinShardCapacity | O(n log(sum of rates)) | O(1) |
| S6 | FraudRings | ~O(n) union-find, or O(V + E) BFS | O(V) |
| S7 | SessionCounts | O(n log n) | O(n) |
| S8 | ParallelCount | O(words / workers) + merge | O(workers · distinct words) |
| S9 | HitCounter | O(1) amortized | O(window) |

### Structures (`problems/structures`)
| # | Problem | Time | Space |
|---|---|---|---|
| D1 | ReverseList | O(n) | O(1) |
| D2 | HasCycle | O(n) | O(1) |
| D3 | LRU | O(1) Get/Put | O(capacity) |
| D4 | LevelOrder | O(n) | O(width) |
| D5 | IsValidBST | O(n) | O(height) |
| D6 | Trie | O(len(word)) per op | O(total characters) |
| D7 | MergeIntervals | O(n log n) | O(n) |
| D8 | NetworkDelay | O((V + E) log V) | O(V + E) |
| D9 | LCS | O(n·m) | O(m) |
| D10 | TopKFrequent | O(n + m log k) | O(m) distinct words |

### Concurrency (`problems/concurrency`)
| # | Problem | Work | Concurrency / memory |
|---|---|---|---|
| C1 | Pipeline | O(n) | one goroutine per stage |
| C2 | ForEachLimit | O(n) calls | at most `limit` in flight; O(n) results |
| C3 | Merge | O(total values) | one goroutine per input |
| C4 | KeyedMutex | O(1) per lock/unlock | O(keys held or awaited) |
| C5 | OrderedMap | O(n) calls | at most `workers` in flight |

## Practice
- [ ] For every problem you solve, write its time and space in a comment
      **before** coding, then check it against the table above.
- [ ] Given any function, name its Big-O before running it.
