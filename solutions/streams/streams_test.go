package streams

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestS1MergeStreams(t *testing.T) {
	s := [][]Event{
		{{1, "a1"}, {4, "a4"}, {9, "a9"}},
		{{2, "b2"}, {4, "b4"}},
		{},
		{{0, "d0"}, {10, "d10"}},
	}
	got := MergeStreams(s)
	var ids []string
	for _, e := range got {
		ids = append(ids, e.ID)
	}
	want := []string{"d0", "a1", "b2", "a4", "b4", "a9", "d10"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
	if len(MergeStreams(nil)) != 0 {
		t.Fatal("no streams should give no events")
	}
	same := [][]Event{{{5, "x1"}, {5, "x2"}}, {{5, "y1"}}}
	var ids2 []string
	for _, e := range MergeStreams(same) {
		ids2 = append(ids2, e.ID)
	}
	if !reflect.DeepEqual(ids2, []string{"x1", "x2", "y1"}) {
		t.Fatalf("ties: got %v, want [x1 x2 y1]", ids2)
	}
}

func TestS2RollingMax(t *testing.T) {
	cases := []struct {
		in   []int
		k    int
		want []int
	}{
		{[]int{1, 3, -1, -3, 5, 3, 6, 7}, 3, []int{3, 3, 5, 5, 6, 7}},
		{[]int{4}, 1, []int{4}},
		{[]int{9, 8, 7, 6}, 2, []int{9, 8, 7}},
		{[]int{1, 2, 3, 4}, 4, []int{4}},
		{[]int{2, 2, 2}, 2, []int{2, 2}},
	}
	for _, c := range cases {
		if got := RollingMax(c.in, c.k); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("RollingMax(%v, %d) = %v, want %v", c.in, c.k, got, c.want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Fatal("want panic for k > len")
		}
	}()
	RollingMax([]int{1}, 2)
}

func TestS3Deduper(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d := NewDeduper(time.Minute)
	if d.Seen("e1", t0) {
		t.Fatal("first sighting reported as duplicate")
	}
	if !d.Seen("e1", t0.Add(59*time.Second)) {
		t.Fatal("retry within the window not caught")
	}
	if d.Seen("e1", t0.Add(2*time.Minute)) {
		t.Fatal("event long outside the window treated as duplicate")
	}
	d2 := NewDeduper(time.Minute)
	d2.Seen("x", t0)
	if d2.Seen("x", t0.Add(time.Minute)) {
		t.Fatal("exactly one window later should not count as a duplicate")
	}
	big := NewDeduper(10 * time.Second)
	for i := 0; i < 10000; i++ {
		big.Seen(fmt.Sprint("id-", i), t0.Add(time.Duration(i)*time.Second))
	}
	if n := big.Len(); n > 11 {
		t.Fatalf("remembering %d IDs; memory must be bounded by the window (about 10)", n)
	}
}

func TestS4JitterBuffer(t *testing.T) {
	j := NewJitterBuffer(100, 3)
	steps := []struct {
		seq  int
		want []string
	}{
		{101, nil}, // waiting for 100
		{102, nil},
		{100, []string{"p100", "p101", "p102"}},
		{100, nil}, // duplicate / late
		{99, nil},  // older than expected
		{104, nil}, // 103 missing
		{105, nil},
		{106, nil}, // 3 buffered: still waiting
		{107, []string{"p104", "p105", "p106", "p107"}}, // 4 > max: give up on 103
		{103, nil}, // too late now
		{108, []string{"p108"}},
	}
	for i, s := range steps {
		got := j.Push(s.seq, fmt.Sprint("p", s.seq))
		if len(got) == 0 && len(s.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, s.want) {
			t.Fatalf("step %d Push(%d) = %v, want %v", i, s.seq, got, s.want)
		}
	}
}

func TestS5MinShardCapacity(t *testing.T) {
	cases := []struct {
		rates  []int
		shards int
		want   int
	}{
		{[]int{7, 2, 5, 10, 8}, 2, 18},
		{[]int{1, 2, 3, 4, 5}, 2, 9},
		{[]int{1, 4, 4}, 3, 4},
		{[]int{10, 5, 13, 4, 8, 4, 5, 11, 14, 9, 16, 10, 20, 8}, 8, 25},
		{[]int{5}, 3, 5},
		{[]int{3, 3, 3}, 1, 9},
	}
	for _, c := range cases {
		if got := MinShardCapacity(c.rates, c.shards); got != c.want {
			t.Fatalf("MinShardCapacity(%v, %d) = %d, want %d", c.rates, c.shards, got, c.want)
		}
	}
}

func TestS6FraudRings(t *testing.T) {
	links := [][2]string{
		{"+1503", "acct-1"}, {"acct-1", "dev-9"}, {"dev-9", "+1971"},
		{"+1206", "acct-2"},
		{"+1415", "+1415"},
		{"acct-3", "dev-4"}, {"dev-4", "acct-3"},
	}
	g, l := FraudRings(links)
	if g != 4 || l != 4 {
		t.Fatalf("got %d groups, largest %d; want 4 and 4", g, l)
	}
	if g, l := FraudRings(nil); g != 0 || l != 0 {
		t.Fatalf("empty: got %d, %d", g, l)
	}
	var chain [][2]string
	for i := 0; i < 50000; i++ {
		chain = append(chain, [2]string{fmt.Sprint(i), fmt.Sprint(i + 1)})
	}
	if g, l := FraudRings(chain); g != 1 || l != 50001 {
		t.Fatalf("long chain: got %d, %d (needs path compression or union by size to stay fast)", g, l)
	}
}

func TestS7SessionCounts(t *testing.T) {
	ev := []CallerEvent{
		{"a", 101}, {"b", 5}, {"a", 10}, {"a", 40}, {"a", 300}, {"b", 6}, {"a", 130},
	}
	got := SessionCounts(ev, 60)
	// a: 10,40 | 101,130 (gap 61 > 60) | 300 -> 3 ; b: 5,6 -> 1
	want := map[string]int{"a": 3, "b": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := SessionCounts([]CallerEvent{{"c", 0}, {"c", 60}}, 60); got["c"] != 1 {
		t.Fatalf("a gap of exactly 60 is the same session: got %v", got)
	}
	if got := SessionCounts(nil, 10); len(got) != 0 {
		t.Fatalf("empty: got %v", got)
	}
}

func TestS8ParallelCount(t *testing.T) {
	chunks := []string{"a b a", "b c", "", "a  a\tc", "d"}
	want := map[string]int{"a": 4, "b": 2, "c": 2, "d": 1}
	for _, w := range []int{1, 2, 3, 10} {
		if got := ParallelCount(chunks, w); !reflect.DeepEqual(got, want) {
			t.Fatalf("workers=%d: got %v, want %v", w, got, want)
		}
	}
	var many []string
	for i := 0; i < 2000; i++ {
		many = append(many, strings.Repeat("x y ", 50))
	}
	got := ParallelCount(many, 8)
	if got["x"] != 100000 || got["y"] != 100000 {
		t.Fatalf("lost counts under concurrency: %v", got)
	}
}

func TestS9HitCounter(t *testing.T) {
	h := NewHitCounter(300)
	h.Hit(1)
	h.Hit(2)
	h.Hit(3)
	if got := h.Count(4); got != 3 {
		t.Fatalf("Count(4) = %d, want 3", got)
	}
	h.Hit(300)
	if got := h.Count(300); got != 4 {
		t.Fatalf("Count(300) = %d, want 4", got)
	}
	// window is (ts-300, ts]: at 301, the hit at 1 has aged out
	if got := h.Count(301); got != 3 {
		t.Fatalf("Count(301) = %d, want 3", got)
	}
	// many hits in the same second
	for i := 0; i < 5; i++ {
		h.Hit(302)
	}
	if got := h.Count(302); got != 7 {
		t.Fatalf("Count(302) = %d, want 7", got)
	}
	// long gap: everything ages out
	if got := h.Count(10_000); got != 0 {
		t.Fatalf("Count(10000) = %d, want 0", got)
	}
	h.Hit(10_000)
	if got := h.Count(10_000); got != 1 {
		t.Fatalf("after gap Count(10000) = %d, want 1", got)
	}
}

func TestS9HitCounterBurst(t *testing.T) {
	h := NewHitCounter(60)
	for i := 0; i < 1_000_000; i++ {
		h.Hit(5)
	}
	if got := h.Count(5); got != 1_000_000 {
		t.Fatalf("Count(5) = %d, want 1000000", got)
	}
	if got := h.Count(65); got != 0 {
		t.Fatalf("Count(65) = %d, want 0", got)
	}
}
