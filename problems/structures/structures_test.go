package structures

import (
	"go/parser"
	"go/token"
	"math"
	"reflect"
	"strconv"
	"testing"
)

// ---- helpers ----

func list(vals ...int) *ListNode {
	var head, tail *ListNode
	for _, v := range vals {
		n := &ListNode{Val: v}
		if head == nil {
			head = n
		} else {
			tail.Next = n
		}
		tail = n
	}
	return head
}

func vals(head *ListNode) []int {
	out := []int{}
	for n := head; n != nil && len(out) < 1000; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

// Null marks a missing child in tree().
const Null = math.MinInt

// tree builds a binary tree from level order, e.g. tree(2, 1, 3) or
// tree(5, 1, 4, Null, Null, 3, 6).
func tree(level ...int) *TreeNode {
	if len(level) == 0 || level[0] == Null {
		return nil
	}
	root := &TreeNode{Val: level[0]}
	queue := []*TreeNode{root}
	i := 1
	for len(queue) > 0 && i < len(level) {
		n := queue[0]
		queue = queue[1:]
		if i < len(level) && level[i] != Null {
			n.Left = &TreeNode{Val: level[i]}
			queue = append(queue, n.Left)
		}
		i++
		if i < len(level) && level[i] != Null {
			n.Right = &TreeNode{Val: level[i]}
			queue = append(queue, n.Right)
		}
		i++
	}
	return root
}

// ---- D1 ----

func TestD1ReverseList(t *testing.T) {
	cases := [][]int{{}, {1}, {1, 2}, {1, 2, 3, 4, 5}}
	for _, c := range cases {
		got := vals(ReverseList(list(c...)))
		want := []int{}
		for i := len(c) - 1; i >= 0; i-- {
			want = append(want, c[i])
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ReverseList(%v) = %v, want %v", c, got, want)
		}
	}
}

// ---- D2 ----

func TestD2HasCycle(t *testing.T) {
	if HasCycle(nil) {
		t.Fatal("nil list has no cycle")
	}
	if HasCycle(list(1, 2, 3, 4)) {
		t.Fatal("straight list has no cycle")
	}
	self := list(1)
	self.Next = self
	if !HasCycle(self) {
		t.Fatal("node pointing at itself is a cycle")
	}
	l := list(1, 2, 3, 4, 5)
	l.Next.Next.Next.Next.Next = l.Next // 5 -> 2
	if !HasCycle(l) {
		t.Fatal("5 -> 2 is a cycle")
	}
}

// ---- D3 ----

func TestD3LRU(t *testing.T) {
	c := NewLRU(2)
	c.Put(1, 10)
	c.Put(2, 20)
	if v, ok := c.Get(1); !ok || v != 10 {
		t.Fatalf("Get(1) = %d,%v; want 10,true", v, ok)
	}
	c.Put(3, 30) // evicts 2 (1 was used more recently)
	if _, ok := c.Get(2); ok {
		t.Fatal("2 should have been evicted")
	}
	c.Put(1, 11) // update moves 1 to most recent
	c.Put(4, 40) // evicts 3
	if _, ok := c.Get(3); ok {
		t.Fatal("3 should have been evicted")
	}
	if v, _ := c.Get(1); v != 11 {
		t.Fatalf("Get(1) = %d, want 11", v)
	}
	if v, _ := c.Get(4); v != 40 {
		t.Fatalf("Get(4) = %d, want 40", v)
	}
	if c.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", c.Len())
	}
	one := NewLRU(1)
	one.Put(1, 1)
	one.Put(2, 2)
	if _, ok := one.Get(1); ok || one.Len() != 1 {
		t.Fatal("capacity 1: second Put should evict the first")
	}
}

func TestD3LRUBuildsItsOwnList(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "structures.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Skip("could not parse dsa.go")
	}
	for _, imp := range f.Imports {
		if p, _ := strconv.Unquote(imp.Path.Value); p == "container/list" {
			t.Fatal("D3 is about building the doubly linked list yourself: don't import container/list")
		}
	}
}

// ---- D4 ----

func TestD4LevelOrder(t *testing.T) {
	if got := LevelOrder(nil); len(got) != 0 {
		t.Fatalf("LevelOrder(nil) = %v, want empty", got)
	}
	got := LevelOrder(tree(3, 9, 20, Null, Null, 15, 7))
	want := [][]int{{3}, {9, 20}, {15, 7}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got = LevelOrder(tree(1, 2, Null, 3, Null, 4))
	want = [][]int{{1}, {2}, {3}, {4}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("left-leaning: got %v, want %v", got, want)
	}
}

// ---- D5 ----

func TestD5IsValidBST(t *testing.T) {
	cases := []struct {
		root *TreeNode
		want bool
	}{
		{nil, true},
		{tree(2, 1, 3), true},
		{tree(5, 1, 4, Null, Null, 3, 6), false}, // 4 is right of 5 but smaller
		{tree(5, 4, 6, Null, Null, 3, 7), false}, // 3 is in 5's right subtree: the classic trap
		{tree(2, 2, 2), false},                   // strictly increasing
		{tree(8, 4, 12, 2, 6, 10, 14), true},
		{tree(math.MinInt+1, Null, math.MaxInt), true}, // extreme values still valid
	}
	for i, c := range cases {
		if got := IsValidBST(c.root); got != c.want {
			t.Fatalf("case %d: IsValidBST = %v, want %v", i, got, c.want)
		}
	}
}

// ---- D6 ----

func TestD6Trie(t *testing.T) {
	tr := NewTrie()
	for _, w := range []string{"call", "caller", "calls", "card", "fraud", "call"} {
		tr.Insert(w)
	}
	for w, want := range map[string]bool{"call": true, "caller": true, "cal": false, "fraud": true, "frau": false, "x": false} {
		if got := tr.Search(w); got != want {
			t.Fatalf("Search(%q) = %v, want %v", w, got, want)
		}
	}
	for p, want := range map[string]int{"cal": 3, "call": 3, "calle": 1, "ca": 4, "": 5, "f": 1, "z": 0} {
		if got := tr.CountPrefix(p); got != want {
			t.Fatalf("CountPrefix(%q) = %d, want %d (distinct words)", p, got, want)
		}
	}
}

// ---- D7 ----

func TestD7MergeIntervals(t *testing.T) {
	cases := []struct {
		in, want [][2]int
	}{
		{nil, [][2]int{}},
		{[][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][2]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][2]int{{1, 4}, {4, 5}}, [][2]int{{1, 5}}},                   // touching merges
		{[][2]int{{8, 10}, {1, 3}, {2, 4}}, [][2]int{{1, 4}, {8, 10}}}, // unsorted input
		{[][2]int{{1, 10}, {2, 3}, {4, 5}}, [][2]int{{1, 10}}},         // contained
	}
	for _, c := range cases {
		in := append([][2]int(nil), c.in...)
		got := MergeIntervals(in)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("MergeIntervals(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// ---- D8 ----

func TestD8NetworkDelay(t *testing.T) {
	edges := [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}}
	// 0->2 (1), 2->1 (3), 1->3 (4): the slowest node is reached at 4
	if got := NetworkDelay(4, edges, 0); got != 4 {
		t.Fatalf("NetworkDelay = %d, want 4", got)
	}
	if got := NetworkDelay(4, edges, 3); got != -1 {
		t.Fatalf("from 3 nothing is reachable: got %d, want -1", got)
	}
	if got := NetworkDelay(1, nil, 0); got != 0 {
		t.Fatalf("single node: got %d, want 0", got)
	}
	big := [][3]int{}
	n := 2000
	for i := 0; i+1 < n; i++ {
		big = append(big, [3]int{i, i + 1, 1}, [3]int{0, i + 1, 10_000})
	}
	if got := NetworkDelay(n, big, 0); got != n-1 {
		t.Fatalf("chain of %d: got %d, want %d", n, got, n-1)
	}
}

// ---- D9 ----

func TestD9LCS(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "abc", 0},
		{"abcde", "ace", 3},
		{"abc", "def", 0},
		{"AGGTAB", "GXTXAYB", 4},
		{"call-started", "call-ended", 7},
	}
	for _, c := range cases {
		if got := LCS(c.a, c.b); got != c.want {
			t.Fatalf("LCS(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// ---- D10 ----

func TestD10TopKFrequent(t *testing.T) {
	words := []string{"fraud", "call", "agent", "call", "fraud", "call", "score", "agent", "fraud"}
	got := TopKFrequent(words, 2)
	want := []string{"call", "fraud"} // both 3: alphabetical
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopKFrequent k=2 = %v, want %v", got, want)
	}
	got = TopKFrequent(words, 4)
	want = []string{"call", "fraud", "agent", "score"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopKFrequent k=4 = %v, want %v", got, want)
	}
	if got := TopKFrequent(words, 0); len(got) != 0 {
		t.Fatalf("k = 0: got %v, want none", got)
	}
	if got := TopKFrequent(nil, 3); len(got) != 0 {
		t.Fatalf("no words: got %v, want none", got)
	}
	if got := TopKFrequent(words, 10); len(got) != 4 {
		t.Fatalf("k larger than distinct words: got %d words, want 4", len(got))
	}
}
