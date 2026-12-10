package streams

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// within fails the test if f takes longer than limit. Sizes are chosen so the
// target complexity finishes in milliseconds (even with -race) while a
// quadratic version needs far longer than the limit.
func within(t *testing.T, limit time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("%s took longer than %v: check it meets the target complexity", what, limit)
	}
}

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
	// ties go to the lower STREAM index, whatever the IDs say
	var ids3 []string
	for _, e := range MergeStreams([][]Event{{{5, "zebra"}}, {{5, "apple"}}}) {
		ids3 = append(ids3, e.ID)
	}
	if !reflect.DeepEqual(ids3, []string{"zebra", "apple"}) {
		t.Fatalf("ties: got %v, want [zebra apple] (stream 0 first)", ids3)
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
	lat := make([]int, 200_000)
	for i := range lat {
		lat[i] = len(lat) - i // falling: the max is always the window's first element
	}
	within(t, 3*time.Second, "RollingMax with n=200,000, k=100,000", func() {
		if got := RollingMax(lat, 100_000); len(got) != 100_001 || got[0] != 200_000 {
			t.Errorf("got %d values starting %v", len(got), got[:1])
		}
	})
	for _, k := range []int{0, -1, 2} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("RollingMax([1], %d): want a panic for k < 1 or k > len", k)
				}
			}()
			RollingMax([]int{1}, k)
		}()
	}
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
	// a duplicate is recorded as the latest sighting, so it restarts the window
	d3 := NewDeduper(time.Minute)
	d3.Seen("r", t0)
	d3.Seen("r", t0.Add(50*time.Second))
	if !d3.Seen("r", t0.Add(100*time.Second)) {
		t.Fatal("100s after the first sighting but 50s after the latest: still a duplicate")
	}
	big := NewDeduper(10 * time.Second)
	for i := 0; i < 10000; i++ {
		big.Seen(fmt.Sprint("id-", i), t0.Add(time.Duration(i)*time.Second))
	}
	// at t=9999s the window holds the IDs seen at 9990..9999; the one from
	// 9989 is exactly 10s old and no longer counts, so it must be gone too
	if n := big.Len(); n != 10 {
		t.Fatalf("remembering %d IDs, want exactly 10: memory must be bounded by the window", n)
	}
	huge := NewDeduper(time.Hour) // every ID stays in the window
	ids := make([]string, 100_000)
	for i := range ids {
		ids[i] = fmt.Sprint("h-", i)
	}
	within(t, 3*time.Second, "100,000 Seen calls with a large window", func() {
		for i, id := range ids {
			huge.Seen(id, t0.Add(time.Duration(i)*time.Millisecond))
		}
	})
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

func pushAll(t *testing.T, name string, j *JitterBuffer, steps []struct {
	seq  int
	want []string
}) {
	t.Helper()
	for i, s := range steps {
		got := j.Push(s.seq, fmt.Sprint("p", s.seq))
		if len(got) == 0 && len(s.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, s.want) {
			t.Fatalf("%s: step %d Push(%d) = %v, want %v", name, i, s.seq, got, s.want)
		}
	}
}

func TestS4JitterBufferGaps(t *testing.T) {
	type step = struct {
		seq  int
		want []string
	}
	// only the gap-free run is released; a gap keeps later packets waiting
	pushAll(t, "gap inside the buffer", NewJitterBuffer(100, 3), []step{
		{101, nil},
		{105, nil},
		{100, []string{"p100", "p101"}}, // 102 is still missing: 105 waits
		{102, []string{"p102"}},         // a late-but-not-skipped packet still releases
		{103, []string{"p103"}},
		{104, []string{"p104", "p105"}},
	})
	// a duplicate of a packet already released is late, not new
	pushAll(t, "duplicate after release", NewJitterBuffer(0, 3), []step{
		{0, []string{"p0"}},
		{1, []string{"p1"}},
		{1, nil},
		{2, []string{"p2"}}, // not [p1 p2]
	})
	// on overflow, skip only up to the lowest buffered packet, then stop at the next gap
	pushAll(t, "overflow with a second gap", NewJitterBuffer(100, 2), []step{
		{102, nil},
		{103, nil},
		{105, []string{"p102", "p103"}}, // 104 is missing: 105 keeps waiting
		{104, []string{"p104", "p105"}},
	})
	// sequence number 0 is a real packet (RTP sequence numbers wrap to 0)
	for run := 0; run < 30; run++ {
		pushAll(t, "seq 0 on overflow", NewJitterBuffer(-1, 3), []step{
			{0, nil},
			{5, nil},
			{6, nil},
			{7, []string{"p0"}}, // overflow: jump to 0, release it; 1 is missing
		})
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
	// a later link can join two groups that already exist
	if g, l := FraudRings([][2]string{{"a", "b"}, {"c", "d"}, {"b", "c"}}); g != 1 || l != 4 {
		t.Fatalf("joining two groups: got %d groups, largest %d; want 1 and 4", g, l)
	}
	if g, l := FraudRings([][2]string{{"a", "b"}, {"c", "d"}, {"e", "f"}, {"d", "e"}, {"b", "c"}}); g != 1 || l != 6 {
		t.Fatalf("joining three groups: got %d groups, largest %d; want 1 and 6", g, l)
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
	before := append([]CallerEvent(nil), ev...)
	got := SessionCounts(ev, 60)
	if !reflect.DeepEqual(ev, before) {
		t.Fatal("the caller's slice was reordered: sort a copy")
	}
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

func TestS9HitCounterMemory(t *testing.T) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	h := NewHitCounter(60)
	for i := 0; i < 1_000_000; i++ {
		h.Hit(5)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	grown := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if h.Count(5) != 1_000_000 {
		t.Fatal("wrong count")
	}
	if grown > 1<<20 {
		t.Fatalf("a million hits in one second kept %d KB alive: memory should depend on the window, not the traffic", grown/1024)
	}
	runtime.KeepAlive(h)
}
