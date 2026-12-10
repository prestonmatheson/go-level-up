# Streams: algorithms for real-time data

Nine problems in the shape stream-processing and ingest systems meet them:
merging sorted shards, rolling windows, dedupe, reordering packets, capacity
planning, linking related records, sessionizing, parallel counting, and
counting in a time window. Streaming questions are mostly about **memory**, so
always say the space cost too.

| # | Problem | Pattern | Target time · space | Time box |
|---|---|---|---|---|
| S1 | MergeStreams | Heap / k-way merge | O(n log k) · O(k) | 25 min |
| S2 | RollingMax | Monotonic deque | O(n) · O(k) | 25 min |
| S3 | Deduper | Map + queue, bounded memory | O(1) amortized · O(IDs in window) | 20 min |
| S4 | JitterBuffer | Ordering with a buffer (map or heap) | O(1) amortized · O(maxBuffered) | 30 min |
| S5 | MinShardCapacity | Binary search on the answer | O(n log sum) · O(1) | 25 min |
| S6 | FraudRings | Union-find (or BFS) | ~O(n) · O(n) | 25 min |
| S7 | SessionCounts | Sort + sweep | O(n log n) · O(n) | 20 min |
| S8 | ParallelCount | Concurrency: fan-out, per-worker state, merge | O(words / workers) · O(workers · distinct) | 20 min |
| S9 | HitCounter | Time buckets + running total | O(1) amortized · O(window) | 20 min |

```sh
go test -race -run TestS1 ./problems/streams/
```

Some tests also check **speed** (a large input with a time limit) or
**memory** (S9). They're sized so the target complexity passes in milliseconds
and a quadratic version can't, so a timeout means "check your complexity," not
"your machine is slow."

## Before writing code, every time

Write a comment with the **pattern**, the **time and memory** cost, and **one
edge case**. Then say the brute force and why it's not enough. For example:
"S2 brute force is O(n·k): recompute each window's max. A deque of indices
keeps candidates in decreasing order, so each element enters and leaves once:
O(n) time, O(k) memory."

## If you're stuck after 10 minutes

Code the brute force, get the small tests passing, and say how you'd improve
it. Then open the hints below, one at a time.

<details>
<summary>Hints (one per problem)</summary>

- **S1:** a min-heap of (At, streamIndex, position). Pop the smallest, push
  that stream's next event.
- **S2:** a slice of *indices* as a deque. Pop from the back while the new
  value is ≥ the back's value; drop the front when it falls out of the window.
- **S3:** a map id → last-seen time, plus a FIFO queue of (id, time). On each
  call, pop expired entries from the front, and stop at the first live one.
  Use one boundary rule in both the expiry and the duplicate check.
- **S4:** one cursor, `next`, and a map seq → payload. Store, then release
  while `next` is in the map. If the map is too big, set `next` to the smallest
  key first.
- **S5:** the answer is between max(rates) and sum(rates). For a guess,
  greedily fill shards; if it needs ≤ shards, try smaller. Decide which side
  of the range your check returns true on *before* writing the loop.
- **S6:** union-find: a parent map with `find` (path compression) and `union`
  (by size). Or build an adjacency map and BFS from each unvisited identifier,
  with one shared visited set.
- **S7:** sort a copy by caller, then time. Walk once; a new session when the
  caller changes or the gap is > `gap`.
- **S8:** send chunk indices to workers over a channel; each worker fills a
  local map and sends it back; merge in one goroutine.
- **S9:** a queue of every timestamp is correct but uses memory per hit, and
  the memory test catches that. Collapse each second into a `(second, count)`
  bucket, and keep a running total in sync for O(1) counts.
</details>
