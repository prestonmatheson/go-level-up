// Package structures: ten problems on the core data structures (linked lists,
// trees, tries, intervals, weighted graphs, DP, heaps).
//
// Routine for every problem (this is what interviewers grade):
//  1. Restate the problem and one edge case.
//  2. Say the brute force and its time/space.
//  3. Name the pattern and the better time/space BEFORE coding.
//  4. Code it, then walk one test case by hand.
//  5. State final time and space without being asked.
//
// Run one: go test -race -run TestD3 ./problems/structures/
package structures

type ListNode struct {
	Val  int
	Next *ListNode
}

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// D1 (linked list, pointer rewiring). Reverse the list in place and return the
// new head. Target: O(n) time, O(1) extra space. Then say the recursive version
// and why its space is O(n).
func ReverseList(head *ListNode) *ListNode {
	panic("TODO")
}

// D2 (fast and slow pointers). Report whether the list loops back on itself.
// The map version is O(n) space; the target is O(1) space.
func HasCycle(head *ListNode) bool {
	panic("TODO")
}

// D3 (hash map + your own doubly linked list). An LRU cache with O(1) Get and
// Put. Build the list yourself (no container/list): a node type with prev and
// next pointers, and sentinel head/tail nodes so you never special-case an
// empty list. Put on an existing key updates the value and makes it most recent.
type LRU struct {
}

func NewLRU(capacity int) *LRU {
	panic("TODO")
}

func (c *LRU) Get(key int) (int, bool) {
	panic("TODO")
}

func (c *LRU) Put(key, value int) {
	panic("TODO")
}

func (c *LRU) Len() int {
	panic("TODO")
}

// D4 (tree BFS). Return node values level by level, left to right.
// 3 / (9, 20) / (15, 7) -> [[3] [9 20] [15 7]]
func LevelOrder(root *TreeNode) [][]int {
	panic("TODO")
}

// D5 (tree DFS with bounds). Is this a valid binary search tree? Every node in
// the left subtree must be strictly less than the node, every node in the right
// subtree strictly greater: checking only the direct children is the trap.
func IsValidBST(root *TreeNode) bool {
	panic("TODO")
}

// D6 (trie). Insert words; Search for an exact word; CountPrefix returns how
// many DISTINCT inserted words start with the prefix ("" counts all words).
// Inserting the same word twice counts once.
type Trie struct {
}

func NewTrie() *Trie {
	panic("TODO")
}

func (t *Trie) Insert(word string) {
	panic("TODO")
}

func (t *Trie) Search(word string) bool {
	panic("TODO")
}

func (t *Trie) CountPrefix(prefix string) int {
	panic("TODO")
}

// D7 (sort + sweep). Merge overlapping intervals [start, end]. Intervals that
// touch ([1,4] and [4,5]) merge. Input may be unsorted. Return sorted by start.
func MergeIntervals(in [][2]int) [][2]int {
	panic("TODO")
}

// D8 (Dijkstra: heap + graph). Nodes are 0..n-1; each edge is {from, to, ms},
// directed, ms >= 0. A signal starts at src. Return how long until every node
// has received it, or -1 if some node can never be reached.
func NetworkDelay(n int, edges [][3]int, src int) int {
	panic("TODO")
}

// D9 (2D dynamic programming). Length of the longest common subsequence of a
// and b (characters in order, not necessarily adjacent). "abcde","ace" -> 3.
// Say the recurrence out loud before coding.
func LCS(a, b string) int {
	panic("TODO")
}

// D10 (counting + heap of size k). The k most frequent words, most frequent
// first; ties broken alphabetically. Target O(n log k), not a full sort.
func TopKFrequent(words []string, k int) []string {
	panic("TODO")
}
