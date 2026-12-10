// Package structures: reference solutions. Each function's comment gives the
// idea in one line and its time and space complexity.
package structures

import (
	"container/heap"
	"math"
	"sort"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// D1 ReverseList. Walk once, pointing each node back at the previous one;
// save next before overwriting it.
// Time O(n), space O(1). (Recursive version: O(n) stack space.)
func ReverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for cur := head; cur != nil; {
		next := cur.Next
		cur.Next = prev
		prev, cur = cur, next
	}
	return prev
}

// D2 HasCycle. Floyd's fast/slow pointers: if there's a loop, fast laps slow.
// Time O(n), space O(1).
func HasCycle(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// D3 LRU. Map key -> node in a doubly linked list (most recent at the front).
// Sentinel head/tail nodes remove empty-list special cases. The map points at
// nodes, which never move, so it never needs rewriting.
// Time O(1) for Get and Put, space O(capacity).
type node struct {
	key, val   int
	prev, next *node
}

type LRU struct {
	cap        int
	items      map[int]*node
	head, tail *node
}

func NewLRU(capacity int) *LRU {
	h, t := &node{}, &node{}
	h.next, t.prev = t, h
	return &LRU{cap: capacity, items: map[int]*node{}, head: h, tail: t}
}

func (c *LRU) unlink(n *node) { n.prev.next, n.next.prev = n.next, n.prev }
func (c *LRU) pushFront(n *node) {
	n.prev, n.next = c.head, c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *LRU) Get(key int) (int, bool) {
	n, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.unlink(n)
	c.pushFront(n)
	return n.val, true
}

func (c *LRU) Put(key, value int) {
	if n, ok := c.items[key]; ok {
		n.val = value
		c.unlink(n)
		c.pushFront(n)
		return
	}
	n := &node{key: key, val: value}
	c.items[key] = n
	c.pushFront(n)
	if len(c.items) > c.cap {
		old := c.tail.prev
		c.unlink(old)
		delete(c.items, old.key)
	}
}

func (c *LRU) Len() int { return len(c.items) }

// D4 LevelOrder. BFS, one level at a time (build the next level's slice).
// Time O(n), space O(width).
func LevelOrder(root *TreeNode) [][]int {
	out := [][]int{}
	if root == nil {
		return out
	}
	q := []*TreeNode{root}
	for len(q) > 0 {
		level := make([]int, 0, len(q))
		next := []*TreeNode{}
		for _, n := range q {
			level = append(level, n.Val)
			if n.Left != nil {
				next = append(next, n.Left)
			}
			if n.Right != nil {
				next = append(next, n.Right)
			}
		}
		out = append(out, level)
		q = next
	}
	return out
}

// D5 IsValidBST. DFS passing the allowed (lo, hi) range down; nil pointers
// mean "no bound", so extreme int values still work.
// Time O(n), space O(height).
func IsValidBST(root *TreeNode) bool {
	var ok func(n *TreeNode, lo, hi *int) bool
	ok = func(n *TreeNode, lo, hi *int) bool {
		if n == nil {
			return true
		}
		if (lo != nil && n.Val <= *lo) || (hi != nil && n.Val >= *hi) {
			return false
		}
		return ok(n.Left, lo, &n.Val) && ok(n.Right, &n.Val, hi)
	}
	return ok(root, nil, nil)
}

// D6 Trie. Each node: children by rune, an end-of-word flag, and a count of
// distinct words passing through it.
// Time O(len(word)) per operation, space O(total characters inserted).
type trieNode struct {
	kids  map[rune]*trieNode
	end   bool
	count int
}

type Trie struct{ root *trieNode }

func NewTrie() *Trie { return &Trie{root: &trieNode{kids: map[rune]*trieNode{}}} }

func (t *Trie) Insert(word string) {
	if t.Search(word) {
		return
	}
	n := t.root
	n.count++
	for _, r := range word {
		next, ok := n.kids[r]
		if !ok {
			next = &trieNode{kids: map[rune]*trieNode{}}
			n.kids[r] = next
		}
		n = next
		n.count++
	}
	n.end = true
}

func (t *Trie) find(s string) *trieNode {
	n := t.root
	for _, r := range s {
		if n = n.kids[r]; n == nil {
			return nil
		}
	}
	return n
}

func (t *Trie) Search(word string) bool {
	n := t.find(word)
	return n != nil && n.end
}

func (t *Trie) CountPrefix(prefix string) int {
	if n := t.find(prefix); n != nil {
		return n.count
	}
	return 0
}

// D7 MergeIntervals. Sort by start, then sweep: extend the last merged
// interval while the next one starts at or before its end.
// Time O(n log n), space O(n) for the output.
func MergeIntervals(in [][2]int) [][2]int {
	out := [][2]int{}
	sort.Slice(in, func(i, j int) bool { return in[i][0] < in[j][0] })
	for _, iv := range in {
		if last := len(out) - 1; last >= 0 && iv[0] <= out[last][1] {
			out[last][1] = max(out[last][1], iv[1])
			continue
		}
		out = append(out, iv)
	}
	return out
}

// D8 NetworkDelay. Dijkstra: min-heap of (distance, node); skip stale
// entries; relax edges. The answer is the largest final distance.
// Time O((V + E) log V), space O(V + E).
type item struct{ node, dist int }
type pq []item

func (p pq) Len() int           { return len(p) }
func (p pq) Less(i, j int) bool { return p[i].dist < p[j].dist }
func (p pq) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x any)        { *p = append(*p, x.(item)) }
func (p *pq) Pop() any          { o := *p; x := o[len(o)-1]; *p = o[:len(o)-1]; return x }

func NetworkDelay(n int, edges [][3]int, src int) int {
	adj := make([][][2]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], [2]int{e[1], e[2]})
	}
	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[src] = 0
	h := &pq{{src, 0}}
	for h.Len() > 0 {
		cur := heap.Pop(h).(item)
		if cur.dist > dist[cur.node] {
			continue
		}
		for _, e := range adj[cur.node] {
			if d := cur.dist + e[1]; d < dist[e[0]] {
				dist[e[0]] = d
				heap.Push(h, item{e[0], d})
			}
		}
	}
	worst := 0
	for _, d := range dist {
		if d == math.MaxInt {
			return -1
		}
		worst = max(worst, d)
	}
	return worst
}

// D9 LCS. dp[i][j] = LCS of a[:i] and b[:j]: match -> dp[i-1][j-1]+1,
// else max(dp[i-1][j], dp[i][j-1]). Only the previous row is needed.
// Time O(len(a) * len(b)), space O(len(b)).
func LCS(a, b string) int {
	prev := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev = cur
	}
	return prev[len(b)]
}

// D10 TopKFrequent. Count with a map, then keep a min-heap of size k whose
// top is the weakest candidate (lower count, or later alphabetically).
// Time O(n + m log k) for n words and m distinct words, space O(m).
type wc struct {
	w string
	c int
}
type wheap []wc

// min-heap by "worst" first: lower count, or later alphabetically
func (h wheap) Len() int { return len(h) }
func (h wheap) Less(i, j int) bool {
	if h[i].c != h[j].c {
		return h[i].c < h[j].c
	}
	return h[i].w > h[j].w
}
func (h wheap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *wheap) Push(x any)   { *h = append(*h, x.(wc)) }
func (h *wheap) Pop() any     { o := *h; x := o[len(o)-1]; *h = o[:len(o)-1]; return x }

func TopKFrequent(words []string, k int) []string {
	counts := map[string]int{}
	for _, w := range words {
		counts[w]++
	}
	h := &wheap{}
	for w, c := range counts {
		heap.Push(h, wc{w, c})
		if h.Len() > k {
			heap.Pop(h)
		}
	}
	out := make([]string, h.Len())
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = heap.Pop(h).(wc).w
	}
	return out
}
