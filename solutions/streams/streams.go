// Package streams: reference solutions. Each function's comment gives the
// idea in one line and its time and space complexity.
package streams

import (
	"container/heap"
	"sort"
	"strings"
	"sync"
	"time"
)

type Event struct {
	At int
	ID string
}

type item struct{ s, i, at int }
type mh []item

func (h mh) Len() int { return len(h) }
func (h mh) Less(a, b int) bool {
	if h[a].at != h[b].at {
		return h[a].at < h[b].at
	}
	return h[a].s < h[b].s
}
func (h mh) Swap(a, b int) { h[a], h[b] = h[b], h[a] }
func (h *mh) Push(x any)   { *h = append(*h, x.(item)) }
func (h *mh) Pop() any     { o := *h; x := o[len(o)-1]; *h = o[:len(o)-1]; return x }

// S1 MergeStreams. k-way merge: a min-heap holds the front event of each
// stream; pop the smallest, push the next event from the same stream.
// Time O(n log k) for n events in k streams, space O(k) beyond the output.
func MergeStreams(streams [][]Event) []Event {
	h := &mh{}
	for s, st := range streams {
		if len(st) > 0 {
			heap.Push(h, item{s, 0, st[0].At})
		}
	}
	var out []Event
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		out = append(out, streams[it.s][it.i])
		if n := it.i + 1; n < len(streams[it.s]) {
			heap.Push(h, item{it.s, n, streams[it.s][n].At})
		}
	}
	return out
}

// S2 RollingMax. Monotonic deque of indices whose values decrease front to
// back; the front is the window max. Each index enters and leaves once.
// Time O(n), space O(k).
func RollingMax(lat []int, k int) []int {
	if k < 1 || k > len(lat) {
		panic("bad k")
	}
	var dq, out []int
	for i, v := range lat {
		for len(dq) > 0 && lat[dq[len(dq)-1]] <= v {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)
		if dq[0] <= i-k {
			dq = dq[1:]
		}
		if i >= k-1 {
			out = append(out, lat[dq[0]])
		}
	}
	return out
}

// S3 Deduper. Map id -> latest sighting plus a FIFO queue of (id, time);
// evict expired entries from the front on each call, deleting the map entry
// only if it still matches (it may have been refreshed since).
// Time O(1) amortized per call, space O(IDs seen within the window).
type seen struct {
	id string
	at time.Time
}

type Deduper struct {
	window time.Duration
	last   map[string]time.Time
	q      []seen
}

func NewDeduper(window time.Duration) *Deduper {
	return &Deduper{window: window, last: map[string]time.Time{}}
}

func (d *Deduper) Seen(id string, at time.Time) bool {
	for len(d.q) > 0 && !at.Before(d.q[0].at.Add(d.window)) {
		f := d.q[0]
		d.q = d.q[1:]
		if d.last[f.id].Equal(f.at) {
			delete(d.last, f.id)
		}
	}
	_, dup := d.last[id]
	d.last[id] = at
	d.q = append(d.q, seen{id, at})
	return dup
}

func (d *Deduper) Len() int { return len(d.last) }

// S4 JitterBuffer. One cursor (next) and a map of early packets; release the
// gap-free run from next. On overflow, jump next to the lowest buffered seq.
// Time O(1) amortized per push, O(maxBuffered) on overflow; space
// O(maxBuffered).
type JitterBuffer struct {
	next, max int
	buf       map[int]string
}

func NewJitterBuffer(first, maxBuffered int) *JitterBuffer {
	return &JitterBuffer{next: first, max: maxBuffered, buf: map[int]string{}}
}

func (j *JitterBuffer) Push(seq int, payload string) []string {
	if seq < j.next {
		return nil
	}
	if _, ok := j.buf[seq]; ok {
		return nil
	}
	j.buf[seq] = payload
	if len(j.buf) > j.max {
		lo := seq
		for s := range j.buf {
			lo = min(lo, s)
		}
		j.next = lo
	}
	var out []string
	for {
		p, ok := j.buf[j.next]
		if !ok {
			break
		}
		out = append(out, p)
		delete(j.buf, j.next)
		j.next++
	}
	return out
}

// S5 MinShardCapacity. Binary search on the answer between max(rates) and
// sum(rates); fits(c) greedily packs shards and counts them.
// Time O(n log(sum)), space O(1).
func MinShardCapacity(rates []int, shards int) int {
	lo, hi := 0, 0
	for _, r := range rates {
		lo = max(lo, r)
		hi += r
	}
	fits := func(c int) bool {
		n, cur := 1, 0
		for _, r := range rates {
			if cur+r > c {
				n++
				cur = 0
			}
			cur += r
		}
		return n <= shards
	}
	for lo < hi {
		mid := lo + (hi-lo)/2
		if fits(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// S6 FraudRings. Union-find with path compression and union by size; count
// roots at the end. (BFS over an adjacency list also works: O(V + E).)
// Time O(n α(n)), effectively O(n); space O(V).
func FraudRings(links [][2]string) (int, int) {
	parent, size := map[string]string{}, map[string]int{}
	var find func(string) string
	find = func(x string) string {
		if _, ok := parent[x]; !ok {
			parent[x], size[x] = x, 1
		}
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	for _, l := range links {
		a, b := find(l[0]), find(l[1])
		if a == b {
			continue
		}
		if size[a] < size[b] {
			a, b = b, a
		}
		parent[b] = a
		size[a] += size[b]
	}
	g, big := 0, 0
	for x := range parent {
		if find(x) == x {
			g++
			big = max(big, size[x])
		}
	}
	return g, big
}

// S7 SessionCounts. Sort a copy by (caller, time), then one sweep: a new
// session when the caller changes or the gap is exceeded.
// Time O(n log n), space O(n).
type CallerEvent struct {
	Caller string
	At     int
}

func SessionCounts(events []CallerEvent, gap int) map[string]int {
	e := append([]CallerEvent(nil), events...)
	sort.Slice(e, func(i, j int) bool {
		if e[i].Caller != e[j].Caller {
			return e[i].Caller < e[j].Caller
		}
		return e[i].At < e[j].At
	})
	out := map[string]int{}
	for i, ev := range e {
		if i == 0 || ev.Caller != e[i-1].Caller || ev.At-e[i-1].At > gap {
			out[ev.Caller]++
		}
	}
	return out
}

// S8 ParallelCount. Workers read chunks from a channel and count into their
// own maps; one goroutine closes results after a WaitGroup; merge at the end.
// Time O(total words / workers) for counting plus O(workers * distinct words)
// to merge; space O(workers * distinct words). No locks needed.
func ParallelCount(chunks []string, workers int) map[string]int {
	jobs := make(chan string)
	results := make(chan map[string]int)
	var wg sync.WaitGroup
	for w := 0; w < max(workers, 1); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := map[string]int{}
			for c := range jobs {
				for _, f := range strings.Fields(c) {
					local[f]++
				}
			}
			results <- local
		}()
	}
	go func() {
		for _, c := range chunks {
			jobs <- c
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(results) }()
	out := map[string]int{}
	for m := range results {
		for k, v := range m {
			out[k] += v
		}
	}
	return out
}

// S9 HitCounter. Buckets of (second, count) in time order plus a running
// total kept equal to the sum of the buckets: add on Hit, subtract on evict.
// Time O(1) amortized per call; space O(window): one bucket per distinct
// second, no matter how many hits arrive in it.
type bucket struct{ ts, n int }

type HitCounter struct {
	window  int
	buckets []bucket
	total   int
}

func NewHitCounter(window int) *HitCounter { return &HitCounter{window: window} }

func (h *HitCounter) evict(ts int) {
	i := 0
	for i < len(h.buckets) && h.buckets[i].ts <= ts-h.window {
		h.total -= h.buckets[i].n // keep total == sum(buckets)
		i++
	}
	h.buckets = h.buckets[i:]
}

func (h *HitCounter) Hit(ts int) {
	h.evict(ts)
	if last := len(h.buckets) - 1; last >= 0 && h.buckets[last].ts == ts {
		h.buckets[last].n++
	} else {
		h.buckets = append(h.buckets, bucket{ts, 1})
	}
	h.total++
}

func (h *HitCounter) Count(ts int) int {
	h.evict(ts)
	return h.total
}
