# Patterns: one problem per common interview pattern

Each problem is labelled with its pattern. Real interviews won't label them, so
for each one, **read the prompt and say why that pattern fits** before you code.
Then cover the label and ask whether you'd have spotted it. The pattern guide
is [`docs/PATTERNS.md`](../../docs/PATTERNS.md).

| # | Problem | Pattern | Target time · space | Time box |
|---|---|---|---|---|
| P1 | PairWithSum | Hash map | O(n) · O(n) | 10 min |
| P2 | LongestUniqueRun | Sliding window | O(n) · O(1) | 20 min |
| P3 | CountRegions | BFS/DFS on a grid | O(rows·cols) · O(rows·cols) | 20 min |
| P4 | FirstBadBuild | Binary search | O(log n) calls · O(1) | 15 min |
| P5 | CountSubarraysWithSum | Prefix sums + map | O(n) · O(n) | 25 min |
| P6 | KClosestServers | Sort (or heap of size k) | O(n log n) · O(n), or O(n log k) · O(k) | 20 min |
| P7 | MinCoins | Dynamic programming | O(amount·coins) · O(amount) | 25 min |
| P8 | DaysUntilWarmer | Monotonic stack | O(n) · O(n) | 25 min |
| P9 | MaxSubarraySum | Running best (Kadane) | O(n) · O(1) | 15 min |
| P10 | LongestSubarrayWithSum | Prefix sums + first index | O(n) · O(n) | 20 min |
| P11 | CountDivisibleSubarrays | Prefix sums mod k | O(n) · O(k) | 20 min |
| P12 | LongestBalanced | Prefix sums (0 → −1) | O(n) · O(n) | 15 min |

P10–P12 are variants of P5. Do P5 first; each variant changes one thing about
what the map stores. Their tests also compare your answer with a brute-force
version on hundreds of random inputs.

```sh
go test -run TestP1 ./problems/patterns/
```

Several tests include a **speed check**: a 200,000-element input with a time
limit. The target complexity finishes in milliseconds; an O(n²) version takes
far longer than the limit. If one times out, it's telling you to find the
faster approach.

## The routine (say it out loud)

1. **Restate** the problem and work the example by hand.
2. **Brute force first, in one sentence**, with its complexity ("check every
   pair: O(n²)").
3. **What is the brute force recomputing?** What a map, a sort, a window or a
   saved answer would remember is usually the pattern.
4. **Write the plan as a comment**, then code.
5. **Edge cases:** empty, one element, duplicates, negatives, all the same.
6. **State the final time and space** without being asked.

If you're stuck after 10 minutes, code the brute force and get it passing on
the small tests. A working O(n²) plus a clear explanation of the faster idea
scores well in most interviews.

<details>
<summary>Hints (one per problem: open only the one you need)</summary>

- **P1:** map value → index. For each element, is `target - v` already in the
  map?
- **P2:** remember where each byte was last seen; on a repeat, move the left
  edge just past the previous copy, but never backwards (`"abba"`).
- **P3:** loop over every cell; each unvisited `#` is a new region, so BFS from
  it and mark everything connected. Mark cells when you enqueue them.
- **P4:** the answer is always in `[lo, hi]`, starting `[0, n]`. Bad middle:
  `hi = mid`. Good middle: `lo = mid + 1`.
- **P5:** running sum; count earlier running sums equal to `sum - k`. Seed the
  map with `{0: 1}`. Look up before you record.
- **P6:** sort a copy with `cmp.Or(cmp.Compare(latency), cmp.Compare(name))`
  and take k.
- **P7:** `dp[a]` = fewest coins for amount a. The last coin can be any
  denomination. `dp[0] = 0`; use a large value for "impossible".
- **P8:** a stack of indices still waiting for a warmer day; each new day
  resolves every colder day on top of the stack.
- **P9:** the best sum ending here is either this value alone, or this value
  plus the best sum ending at the previous index.
- **P10:** like P5, but store the *first* index where each running sum
  appeared (seed sum 0 at index −1).
- **P11:** two running sums with the same remainder mod k bracket a divisible
  subarray. Watch out: Go's `%` can return negatives.
- **P12:** count 0 as −1. Equal counts means the sum is 0, so it's P10 with
  k = 0.
</details>
