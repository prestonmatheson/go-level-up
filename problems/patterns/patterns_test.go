package patterns

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestP1PairWithSum(t *testing.T) {
	cases := []struct {
		nums         []int
		target       int
		wantI, wantJ int
	}{
		{[]int{2, 7, 11, 15}, 9, 0, 1},
		{[]int{3, 2, 4}, 6, 1, 2},
		{[]int{3, 3}, 6, 0, 1}, // same value, different elements
		{[]int{5}, 10, -1, -1}, // can't use one element twice
		{[]int{}, 0, -1, -1},
		{[]int{1, 4, 2, 3}, 5, 0, 1}, // (0,1) has the smallest j
		{[]int{-3, 4, 3, 90}, 0, 0, 2},
	}
	for _, c := range cases {
		i, j := PairWithSum(c.nums, c.target)
		if i != c.wantI || j != c.wantJ {
			t.Fatalf("PairWithSum(%v, %d) = (%d, %d), want (%d, %d)", c.nums, c.target, i, j, c.wantI, c.wantJ)
		}
	}
}

func TestP2LongestUniqueRun(t *testing.T) {
	cases := map[string]int{"abcabcbb": 3, "bbbb": 1, "pwwkew": 3, "": 0, "a": 1, "abba": 2, "dvdf": 3, "abcdef": 6}
	for in, want := range cases {
		if got := LongestUniqueRun(in); got != want {
			t.Fatalf("LongestUniqueRun(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestP3CountRegions(t *testing.T) {
	grid := []string{
		"##..#",
		"#...#",
		"..#..",
		".....",
		"##.##",
	}
	if got := CountRegions(grid); got != 5 {
		t.Fatalf("got %d regions, want 5", got)
	}
	if got := CountRegions([]string{"....", "...."}); got != 0 {
		t.Fatalf("empty map: got %d, want 0", got)
	}
	if got := CountRegions([]string{"#.#", ".#.", "#.#"}); got != 5 {
		t.Fatalf("diagonals don't connect: got %d, want 5", got)
	}
	snake := []string{"###", "..#", "###"}
	if got := CountRegions(snake); got != 1 {
		t.Fatalf("snake: got %d, want 1", got)
	}
	if snake[0] != "###" {
		t.Fatal("input was modified")
	}
}

func TestP4FirstBadBuild(t *testing.T) {
	for _, n := range []int{1, 2, 7, 100, 1000} {
		for first := 0; first <= n; first++ {
			calls := 0
			got := FirstBadBuild(n, func(i int) bool { calls++; return i >= first })
			if got != first {
				t.Fatalf("n=%d first=%d: got %d", n, first, got)
			}
			limit := 1
			for x := n; x > 0; x /= 2 {
				limit++
			}
			if calls > limit+1 {
				t.Fatalf("n=%d: %d calls to isBad, want O(log n) (about %d)", n, calls, limit)
			}
		}
	}
}

func TestP5CountSubarraysWithSum(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, 1, 1}, 2, 2},
		{[]int{1, 2, 3}, 3, 2},
		{[]int{1, -1, 0}, 0, 3},
		{[]int{}, 0, 0},
		{[]int{5}, 5, 1},
		{[]int{3, 4, 7, 2, -3, 1, 4, 2}, 7, 4},
	}
	for _, c := range cases {
		if got := CountSubarraysWithSum(c.nums, c.k); got != c.want {
			t.Fatalf("CountSubarraysWithSum(%v, %d) = %d, want %d", c.nums, c.k, got, c.want)
		}
	}
}

func TestP6KClosestServers(t *testing.T) {
	servers := []Server{{"us-east", 40}, {"eu-west", 90}, {"us-west", 20}, {"ap-south", 150}, {"ca-central", 40}, {"sa-east", 120}}
	if got := KClosestServers(servers, 3); !reflect.DeepEqual(got, []string{"us-west", "ca-central", "us-east"}) {
		t.Fatalf("got %v, want [us-west ca-central us-east]", got)
	}
	if got := KClosestServers(servers, 10); len(got) != 6 {
		t.Fatalf("k > n: got %v, want all 6", got)
	}
	if got := KClosestServers(servers, 0); len(got) != 0 {
		t.Fatalf("k = 0: got %v, want none", got)
	}
	if servers[0].Name != "us-east" {
		t.Fatal("input order was changed")
	}
}

func TestP7MinCoins(t *testing.T) {
	cases := []struct {
		coins  []int
		amount int
		want   int
	}{
		{[]int{1, 2, 5}, 11, 3},
		{[]int{2}, 3, -1},
		{[]int{1}, 0, 0},
		{[]int{1, 3, 4}, 6, 2}, // greedy (4+1+1) is wrong; 3+3 is right
		{[]int{2, 5, 10, 1}, 27, 4},
		{[]int{186, 419, 83, 408}, 6249, 20},
	}
	for _, c := range cases {
		if got := MinCoins(c.coins, c.amount); got != c.want {
			t.Fatalf("MinCoins(%v, %d) = %d, want %d", c.coins, c.amount, got, c.want)
		}
	}
}

func TestP8DaysUntilWarmer(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{73, 74, 75, 71, 69, 72, 76, 73}, []int{1, 1, 4, 2, 1, 1, 0, 0}},
		{[]int{30, 40, 50, 60}, []int{1, 1, 1, 0}},
		{[]int{60, 50, 40}, []int{0, 0, 0}},
		{[]int{50, 50, 51}, []int{2, 1, 0}}, // equal isn't warmer
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		got := DaysUntilWarmer(c.in)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("DaysUntilWarmer(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestP9MaxSubarraySum(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{-3, -1, -2}, -1}, // all negative: the best single element
		{[]int{5}, 5},
		{[]int{5, 4, -1, 7, 8}, 23},
		{[]int{2, -1, 2, -10, 3}, 3},
	}
	for _, c := range cases {
		if got := MaxSubarraySum(c.nums); got != c.want {
			t.Fatalf("MaxSubarraySum(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Fatal("want a panic on empty input")
		}
	}()
	MaxSubarraySum(nil)
}

// brute-force references for the prefix-sum variants: O(n^2) or O(n^3), but
// obviously correct, so the fast versions are checked against them.
func bruteLongestWithSum(nums []int, k int) int {
	best := 0
	for i := range nums {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if sum == k {
				best = max(best, j-i+1)
			}
		}
	}
	return best
}

func bruteCountDivisible(nums []int, k int) int {
	n := 0
	for i := range nums {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if sum%k == 0 {
				n++
			}
		}
	}
	return n
}

func bruteLongestBalanced(bits []int) int {
	best := 0
	for i := range bits {
		zeros, ones := 0, 0
		for j := i; j < len(bits); j++ {
			if bits[j] == 0 {
				zeros++
			} else {
				ones++
			}
			if zeros == ones {
				best = max(best, j-i+1)
			}
		}
	}
	return best
}

func randInts(r *rand.Rand, n, lo, hi int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = lo + r.Intn(hi-lo+1)
	}
	return out
}

func TestP10LongestSubarrayWithSum(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, -1, 5, -2, 3}, 3, 4},
		{[]int{-2, -1, 2, 1}, 1, 2},
		{[]int{1, 2, 3}, 7, 0},
		{nil, 0, 0},
		{[]int{0, 0, 0}, 0, 3},
	}
	for _, c := range cases {
		if got := LongestSubarrayWithSum(c.nums, c.k); got != c.want {
			t.Fatalf("LongestSubarrayWithSum(%v, %d) = %d, want %d", c.nums, c.k, got, c.want)
		}
	}
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 300; i++ {
		nums := randInts(r, r.Intn(30), -5, 5)
		k := r.Intn(11) - 5
		if got, want := LongestSubarrayWithSum(nums, k), bruteLongestWithSum(nums, k); got != want {
			t.Fatalf("LongestSubarrayWithSum(%v, %d) = %d, want %d", nums, k, got, want)
		}
	}
}

func TestP11CountDivisibleSubarrays(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{4, 5, 0, -2, -3, 1}, 5, 7},
		{[]int{5}, 9, 0},
		{[]int{-1, 2, 9}, 2, 2},
		{[]int{0, 0}, 3, 3},
	}
	for _, c := range cases {
		if got := CountDivisibleSubarrays(c.nums, c.k); got != c.want {
			t.Fatalf("CountDivisibleSubarrays(%v, %d) = %d, want %d", c.nums, c.k, got, c.want)
		}
	}
	r := rand.New(rand.NewSource(2))
	for i := 0; i < 300; i++ {
		nums := randInts(r, r.Intn(30), -9, 9)
		k := 1 + r.Intn(7)
		if got, want := CountDivisibleSubarrays(nums, k), bruteCountDivisible(nums, k); got != want {
			t.Fatalf("CountDivisibleSubarrays(%v, %d) = %d, want %d", nums, k, got, want)
		}
	}
}

func TestP12LongestBalanced(t *testing.T) {
	cases := []struct {
		bits []int
		want int
	}{
		{[]int{0, 1}, 2},
		{[]int{0, 1, 0}, 2},
		{[]int{0, 0, 1, 0, 1, 1}, 6},
		{[]int{1, 1, 1}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := LongestBalanced(c.bits); got != c.want {
			t.Fatalf("LongestBalanced(%v) = %d, want %d", c.bits, got, c.want)
		}
	}
	r := rand.New(rand.NewSource(3))
	for i := 0; i < 300; i++ {
		bits := randInts(r, r.Intn(30), 0, 1)
		if got, want := LongestBalanced(bits), bruteLongestBalanced(bits); got != want {
			t.Fatalf("LongestBalanced(%v) = %d, want %d", bits, got, want)
		}
	}
}
