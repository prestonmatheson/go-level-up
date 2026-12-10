# Structures: the core data structures

Linked lists, trees, tries, intervals, weighted graphs, 2D dynamic programming
and heaps, including building an LRU cache from scratch.

| # | Problem | Pattern | Target time · space |
|---|---|---|---|
| D1 | ReverseList | pointer rewiring | O(n) · O(1) |
| D2 | HasCycle | fast/slow pointers | O(n) · O(1) |
| D3 | LRU (build the list yourself) | map + doubly linked list + sentinels | O(1) Get/Put · O(capacity) |
| D4 | LevelOrder | tree BFS by level | O(n) · O(width) |
| D5 | IsValidBST | DFS passing min/max bounds | O(n) · O(height) |
| D6 | Trie | prefix tree with counts | O(len(word)) per op · O(total chars) |
| D7 | MergeIntervals | sort + sweep | O(n log n) · O(n) |
| D8 | NetworkDelay | Dijkstra (heap) | O((V + E) log V) · O(V + E) |
| D9 | LCS | 2D DP, then 1D rows | O(n·m) · O(m) |
| D10 | TopKFrequent | count + min-heap of size k | O(n log k) · O(distinct words) |

Run one: `go test -race -run TestD5 ./problems/structures/`

## The routine (every problem, out loud)
1. Restate it and name one edge case.
2. Brute force and its cost.
3. Pattern + better cost **before** coding.
4. Code, then trace one test by hand.
5. Final time and space, unprompted.

Time-box: 25 minutes each. If stuck at 10 minutes, open the hint for that one
problem only.

## Mastery check
A problem is done when you can solve it **cold, a few days later, without
hints, in under 20 minutes**, and explain why the pattern fits. Redo each one cold
a few days after you first solve it.

<details>
<summary>Hints (one per problem, open only the one you need)</summary>

- **D1**: three pointers: `prev`, `cur`, `next`. Save `next` before you
  overwrite `cur.Next`.
- **D2**: slow moves 1, fast moves 2. If there's a loop, fast laps slow and
  they meet. If fast hits nil, there's no loop.
- **D3**: `map[int]*node`; node has `key, val, prev, next`. Sentinel `head` and
  `tail` nodes mean every real node always has both neighbours. Two helpers do
  all the work: `unlink(n)` and `pushFront(n)`. Store the key in the node so
  eviction can delete it from the map.
- **D4**: process the queue one level at a time: note `len(queue)` at the start
  of the level, or build a `next` slice.
- **D5**: pass down the allowed range `(lo, hi)`. Going left tightens `hi` to
  the node's value; going right tightens `lo`. Use pointers (or a flag) for
  "no bound" so extreme ints still work.
- **D6**: each node: `children map[rune]*node`, `end bool`, and a `count` of
  distinct words passing through. Only increment counts if the word wasn't
  already present.
- **D7**: sort by start. Keep the last merged interval; if the next start is
  `<=` its end, extend the end with `max`; otherwise append.
- **D8**: adjacency list; `dist` array starting at infinity; min-heap of
  `(dist, node)`. Pop the smallest; skip it if it's stale (bigger than
  `dist[node]`); relax its edges. Answer is the max of `dist`, or -1 if any is
  still infinity.
- **D9**: `dp[i][j]` = LCS of the first i chars of a and first j of b. If the
  chars match, `dp[i-1][j-1] + 1`; else `max(dp[i-1][j], dp[i][j-1])`. Then
  notice you only need the previous row.
- **D10**: count with a map. Keep a min-heap of size k where the "smallest" is
  the worst candidate (lower count, or later alphabetically). Push each, pop if
  over k. Pop all at the end and reverse.
</details>
