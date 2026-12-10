// Package patterns: reference solutions. Each function's comment gives the
// idea in one line and its time and space complexity.
package patterns

import (
	"cmp"
	"slices"
)

// P1 PairWithSum. Hash map of value -> first index; for each element, look up
// the partner target-v among earlier ones.
// Time O(n), space O(n).
func PairWithSum(nums []int, target int) (int, int) {
	seen := map[int]int{}
	for j, v := range nums {
		if i, ok := seen[target-v]; ok {
			return i, j
		}
		if _, ok := seen[v]; !ok {
			seen[v] = j // keep the first index so i is as small as possible
		}
	}
	return -1, -1
}

// P2 LongestUniqueRun. Sliding window [left, right] that never contains a
// repeat; on a repeat, jump left past the previous copy (never backwards).
// Time O(n), space O(1): a fixed 256-entry table for bytes.
func LongestUniqueRun(s string) int {
	var last [256]int // 1 + index where each byte was last seen; 0 = not seen
	best, left := 0, 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		left = max(left, last[c])
		last[c] = right + 1
		best = max(best, right-left+1)
	}
	return best
}

// P3 CountRegions. Scan every cell; each unvisited '#' starts a new region,
// and a BFS marks everything connected to it.
// Time O(rows*cols), space O(rows*cols) for the visited grid and queue.
func CountRegions(grid []string) int {
	if len(grid) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	seen := make([][]bool, rows)
	for i := range seen {
		seen[i] = make([]bool, cols)
	}
	type pt struct{ r, c int }
	n := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != '#' || seen[r][c] {
				continue
			}
			n++
			q := []pt{{r, c}}
			seen[r][c] = true // mark when enqueued, not when dequeued
			for len(q) > 0 {
				p := q[0]
				q = q[1:]
				for _, d := range []pt{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					nr, nc := p.r+d.r, p.c+d.c
					if nr >= 0 && nr < rows && nc >= 0 && nc < cols && !seen[nr][nc] && grid[nr][nc] == '#' {
						seen[nr][nc] = true
						q = append(q, pt{nr, nc})
					}
				}
			}
		}
	}
	return n
}

// P4 FirstBadBuild. Binary search on a monotonic condition; the answer is
// always in [lo, hi]. A bad middle might be the answer (keep it); a good one
// can't be (drop it).
// Time O(log n) calls to isBad, space O(1).
func FirstBadBuild(n int, isBad func(int) bool) int {
	lo, hi := 0, n // hi = n covers "none are bad"
	for lo < hi {
		mid := lo + (hi-lo)/2 // can't overflow; always < hi
		if isBad(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// P5 CountSubarraysWithSum. Prefix sums: a subarray's sum is
// (running sum here) - (running sum before its start). Count earlier running
// sums equal to sum-k. Seed {0: 1} for subarrays starting at index 0.
// Time O(n), space O(n).
func CountSubarraysWithSum(nums []int, k int) int {
	seen := map[int]int{0: 1}
	sum, n := 0, 0
	for _, v := range nums {
		sum += v
		n += seen[sum-k] // look up first...
		seen[sum]++      // ...then record this point
	}
	return n
}

type Server struct {
	Name      string
	LatencyMs int
}

func compareServers(a, b Server) int {
	return cmp.Or(
		cmp.Compare(a.LatencyMs, b.LatencyMs), // lower latency first
		cmp.Compare(a.Name, b.Name),           // tie: alphabetical
	)
}

// P6 KClosestServers. Sort a copy by (latency, name) and take k.
// Time O(n log n), space O(n). For a huge stream with small k, a max-heap
// capped at k gives O(n log k) time and O(k) space (see docs/PATTERNS.md).
func KClosestServers(servers []Server, k int) []string {
	sorted := slices.Clone(servers) // don't reorder the caller's slice
	slices.SortFunc(sorted, compareServers)
	k = max(0, min(k, len(sorted)))
	out := make([]string, k)
	for i := range k {
		out[i] = sorted[i].Name
	}
	return out
}

// P7 MinCoins. Bottom-up DP: dp[a] = fewest coins to make amount a. The last
// coin can be any denomination c <= a, so dp[a] = 1 + min(dp[a-c]).
// Time O(amount * len(coins)), space O(amount).
func MinCoins(coins []int, amount int) int {
	const inf = 1 << 30 // "impossible": never wins a min
	dp := make([]int, amount+1)
	for a := 1; a <= amount; a++ {
		dp[a] = inf
		for _, c := range coins {
			if c <= a && dp[a-c]+1 < dp[a] {
				dp[a] = dp[a-c] + 1
			}
		}
	}
	if dp[amount] >= inf {
		return -1
	}
	return dp[amount]
}

// P8 DaysUntilWarmer. Monotonic stack of indices still waiting for a warmer
// day; each new temperature resolves every colder day on top of the stack.
// Time O(n) (each index pushed and popped once), space O(n).
func DaysUntilWarmer(temps []int) []int {
	out := make([]int, len(temps))
	var stack []int
	for i, t := range temps {
		for len(stack) > 0 && temps[stack[len(stack)-1]] < t {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			out[j] = i - j
		}
		stack = append(stack, i)
	}
	return out
}

// P9 MaxSubarraySum. Kadane: the best sum ending here is either this value
// alone or this value added to the best sum ending at the previous index.
// Time O(n), space O(1).
func MaxSubarraySum(nums []int) int {
	if len(nums) == 0 {
		panic("MaxSubarraySum: empty input")
	}
	best, cur := nums[0], nums[0]
	for _, v := range nums[1:] {
		cur = max(v, cur+v)
		best = max(best, cur)
	}
	return best
}

// P10 LongestSubarrayWithSum. Same prefix-sum idea as P5, but for the longest
// subarray: store the FIRST index where each running sum appeared (seed
// sum 0 at index -1), and measure from there.
// Time O(n), space O(n).
func LongestSubarrayWithSum(nums []int, k int) int {
	first := map[int]int{0: -1}
	sum, best := 0, 0
	for i, v := range nums {
		sum += v
		if j, ok := first[sum-k]; ok {
			best = max(best, i-j)
		}
		if _, ok := first[sum]; !ok {
			first[sum] = i // only the earliest gives the longest
		}
	}
	return best
}

// P11 CountDivisibleSubarrays. A subarray's sum is divisible by k exactly when
// the running sums at its two ends have the same remainder mod k. Count
// earlier remainders equal to this one. Normalize negatives.
// Time O(n), space O(k).
func CountDivisibleSubarrays(nums []int, k int) int {
	seen := map[int]int{0: 1}
	sum, n := 0, 0
	for _, v := range nums {
		sum += v
		r := ((sum % k) + k) % k // Go's % keeps the sign of sum
		n += seen[r]
		seen[r]++
	}
	return n
}

// P12 LongestBalanced. Treat 0 as -1 and 1 as +1; equal counts means a sum of
// 0, so this is P10 with k = 0.
// Time O(n), space O(n).
func LongestBalanced(bits []int) int {
	first := map[int]int{0: -1}
	sum, best := 0, 0
	for i, b := range bits {
		if b == 0 {
			sum--
		} else {
			sum++
		}
		if j, ok := first[sum]; ok {
			best = max(best, i-j)
		} else {
			first[sum] = i
		}
	}
	return best
}
