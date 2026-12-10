// Package patterns is twelve problems, one or more per common interview pattern.
// Each problem names its pattern in the comment, so the goal is twofold:
// recognize why that pattern fits, and type it from memory.
//
// Before coding each one, write a one-line comment: the pattern, the idea,
// and the time complexity. That's what an interviewer wants to hear first.
package patterns

// P1 (hash map, easy). PairWithSum returns the indices i < j of two different
// elements that add up to target, or (-1, -1) if there is no such pair. If
// several pairs exist, return the one whose j is smallest (and then the
// smallest i). Aim for O(n).
// [2,7,11,15], 9 -> (0, 1)
func PairWithSum(nums []int, target int) (int, int) {
	panic("TODO")
}

// P2 (sliding window, medium). LongestUniqueRun returns the length of the
// longest substring of s with no repeated byte. Aim for O(n).
// "abcabcbb" -> 3 ("abc"), "bbbb" -> 1, "pwwkew" -> 3 ("wke")
func LongestUniqueRun(s string) int {
	panic("TODO")
}

// P3 (BFS/DFS on a grid, medium). CountRegions counts groups of '#' cells
// connected up/down/left/right (not diagonally). Think: outage regions on a
// datacenter map. Don't modify the input.
func CountRegions(grid []string) int {
	panic("TODO")
}

// P4 (binary search, medium). FirstBadBuild: builds 0..n-1 were made in
// order; once a build is bad, every later one is bad too. Return the index of
// the first bad build using O(log n) calls to isBad, or n if none are bad.
func FirstBadBuild(n int, isBad func(int) bool) int {
	panic("TODO")
}

// P5 (prefix sums + hash map, medium). CountSubarraysWithSum returns how many
// contiguous, non-empty subarrays sum to exactly k. Values can be negative,
// so a sliding window doesn't work here. Aim for O(n).
// [1,1,1], 2 -> 2;  [1,-1,0], 0 -> 3
func CountSubarraysWithSum(nums []int, k int) int {
	panic("TODO")
}

// P6 (heap, medium). KClosestServers returns the names of the k servers with
// the lowest latency, lowest first; ties go to the alphabetically first name.
// If k > len(servers), return all of them. Use a heap, or explain why sorting
// is fine for your input size.
type Server struct {
	Name      string
	LatencyMs int
}

func KClosestServers(servers []Server, k int) []string {
	panic("TODO")
}

// P7 (dynamic programming, medium). MinCoins returns the fewest coins that
// add up to amount, using unlimited coins of each denomination, or -1 if it
// can't be done. amount 0 needs 0 coins.
// [1,2,5], 11 -> 3 (5+5+1);  [2], 3 -> -1
func MinCoins(coins []int, amount int) int {
	panic("TODO")
}

// P8 (monotonic stack, medium-hard). DaysUntilWarmer returns, for each day,
// how many days you'd wait for a strictly warmer temperature, or 0 if none
// comes. Aim for O(n).
// [73,74,75,71,69,72,76,73] -> [1,1,4,2,1,1,0,0]
func DaysUntilWarmer(temps []int) []int {
	panic("TODO")
}

// P9 (running best / Kadane, medium).
// MaxSubarraySum returns the largest sum of any contiguous, non-empty
// subarray. Think: the busiest stretch of a metric. Aim for O(n).
// Panics on empty input.
// [-2,1,-3,4,-1,2,1,-5,4] -> 6 ([4,-1,2,1]);  [-3,-1,-2] -> -1
func MaxSubarraySum(nums []int) int {
	panic("TODO")
}

// P10 (prefix sums + map, medium; a variant of P5). LongestSubarrayWithSum
// returns the length of the longest contiguous subarray that sums to exactly
// k, or 0 if there is none. Values can be negative. Aim for O(n).
// [1,-1,5,-2,3], 3 -> 4 ([1,-1,5,-2]);  [-2,-1,2,1], 1 -> 2 ([-1,2])
func LongestSubarrayWithSum(nums []int, k int) int {
	panic("TODO")
}

// P11 (prefix sums + map, medium; a variant of P5). CountDivisibleSubarrays
// returns how many contiguous, non-empty subarrays have a sum divisible by k
// (k > 0). Values can be negative. Aim for O(n).
// [4,5,0,-2,-3,1], 5 -> 7
func CountDivisibleSubarrays(nums []int, k int) int {
	panic("TODO")
}

// P12 (prefix sums + map, medium; a variant of P10). LongestBalanced returns
// the length of the longest contiguous subarray of bits (each 0 or 1) with as
// many 0s as 1s. Aim for O(n).
// [0,1,0] -> 2;  [0,0,1,0,1,1] -> 6
func LongestBalanced(bits []int) int {
	panic("TODO")
}
