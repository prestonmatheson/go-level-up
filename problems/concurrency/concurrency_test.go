package concurrency

import (
	"context"
	"errors"
	"math/rand"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// settle waits for goroutines to drop back to the baseline: your code must not
// leave anything running after it returns or after ctx is canceled.
func settle(t *testing.T, baseline int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= baseline {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("goroutine leak: %d running, baseline %d", runtime.NumGoroutine(), baseline)
}

// ---- C1 ----

func TestC1Pipeline(t *testing.T) {
	base := runtime.NumGoroutine()
	ctx := context.Background()
	got, err := Sum(ctx, Square(ctx, Generate(ctx, 100)))
	if err != nil || got != 338350 {
		t.Fatalf("Sum of squares 1..100 = %d, %v; want 338350, nil", got, err)
	}
	settle(t, base)
}

func TestC1PipelineCancel(t *testing.T) {
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	out := Square(ctx, Generate(ctx, 1_000_000))
	for i := 0; i < 3; i++ {
		<-out
	}
	cancel() // walk away mid-stream: both stages must exit
	settle(t, base)

	ctx2, cancel2 := context.WithCancel(context.Background())
	go func() { time.Sleep(20 * time.Millisecond); cancel2() }()
	_, err := Sum(ctx2, Square(ctx2, Generate(ctx2, 1<<40)))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Sum after cancel: err = %v, want context.Canceled", err)
	}
	settle(t, base)
}

// ---- C2 ----

func TestC2ForEachLimit(t *testing.T) {
	base := runtime.NumGoroutine()
	var running, peak atomic.Int64
	items := make([]int, 40)
	for i := range items {
		items[i] = i
	}
	got, err := ForEachLimit(context.Background(), items, 4, func(ctx context.Context, v int) (int, error) {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(2 * time.Millisecond)
		running.Add(-1)
		return v * v, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range got {
		if v != i*i {
			t.Fatalf("result[%d] = %d, want %d: results must be in input order", i, v, i*i)
		}
	}
	if p := peak.Load(); p > 4 || p < 2 {
		t.Fatalf("peak concurrency %d: want between 2 and 4 (limit 4, and actually parallel)", p)
	}
	settle(t, base)
}

var errBoom = errors.New("boom")

func TestC2ForEachLimitError(t *testing.T) {
	base := runtime.NumGoroutine()
	var started atomic.Int64
	items := make([]int, 100)
	for i := range items {
		items[i] = i
	}
	start := time.Now()
	_, err := ForEachLimit(context.Background(), items, 3, func(ctx context.Context, v int) (int, error) {
		started.Add(1)
		switch {
		case v < 5:
			time.Sleep(time.Millisecond)
			return v, nil
		case v == 5:
			time.Sleep(5 * time.Millisecond) // let 6 and 7 start and block first
			return 0, errBoom
		}
		select { // everything after 5 waits for cancellation
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(3 * time.Second):
			return v, nil
		}
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want errBoom (the first real error, not context.Canceled)", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("the error should cancel the others: fn's ctx must be canceled")
	}
	if s := started.Load(); s > 20 {
		t.Fatalf("%d items started: after the error, stop starting new work", s)
	}
	settle(t, base)
}

// ---- C3 ----

func TestC3Merge(t *testing.T) {
	base := runtime.NumGoroutine()
	src := func(vals ...int) <-chan int {
		ch := make(chan int)
		go func() {
			defer close(ch)
			for _, v := range vals {
				ch <- v
			}
		}()
		return ch
	}
	var got []int
	for v := range Merge(context.Background(), src(1, 4, 7), src(2, 5), src(), src(3, 6, 8, 9)) {
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Fatalf("merged %v", got)
	}
	settle(t, base)
}

func TestC3MergeCancel(t *testing.T) {
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	never1, never2 := make(chan int), make(chan int) // never close, never send
	out := Merge(ctx, never1, never2)
	cancel()
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("unexpected value")
		}
	case <-time.After(time.Second):
		t.Fatal("output must close after ctx is canceled")
	}
	settle(t, base)
}

// The consumer reads one value, cancels, and stops reading: a forwarder that
// was holding a value must not stay blocked on its send to the output.
func TestC3MergeConsumerLeaves(t *testing.T) {
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	busy := func() <-chan int { // an input that always has another value ready
		ch := make(chan int)
		go func() {
			for i := 0; ; i++ {
				select {
				case ch <- i:
				case <-ctx.Done():
					return
				}
			}
		}()
		return ch
	}
	out := Merge(ctx, busy(), busy())
	<-out
	time.Sleep(20 * time.Millisecond) // let the forwarders pick up their next values
	cancel()                          // and walk away without reading again
	settle(t, base)
}

// ---- C4 ----

func TestC4KeyedMutexSerializesSameKey(t *testing.T) {
	km := NewKeyedMutex()
	var countA, countB int // plain ints: only safe if same-key Lock serializes
	var wg sync.WaitGroup
	for g := 0; g < 50; g++ {
		key, target := "a", &countA
		if g%2 == 1 {
			key, target = "b", &countB
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				unlock := km.Lock(key)
				*target++ // the race detector flags this if same-key access isn't serialized
				unlock()
			}
		}()
	}
	wg.Wait()
	if countA != 2500 || countB != 2500 {
		t.Fatalf("counts a=%d b=%d, want 2500 each", countA, countB)
	}
	if km.Len() != 0 {
		t.Fatalf("Len() = %d after all unlocks, want 0 (clean up idle keys)", km.Len())
	}
}

func TestC4KeyedMutexDifferentKeysConcurrent(t *testing.T) {
	km := NewKeyedMutex()
	unlockA := km.Lock("a")
	done := make(chan struct{})
	go func() {
		unlockB := km.Lock("b") // must not wait for "a"
		unlockB()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal(`Lock("b") blocked while "a" was held`)
	}
	blocked := make(chan struct{})
	go func() {
		u := km.Lock("a") // must wait
		close(blocked)
		u()
	}()
	select {
	case <-blocked:
		t.Fatal(`second Lock("a") got in while "a" was held`)
	case <-time.After(50 * time.Millisecond):
	}
	unlockA()
	select {
	case <-blocked:
	case <-time.After(time.Second):
		t.Fatal(`second Lock("a") never got in after unlock`)
	}
}

// ---- C5 ----

func TestC5OrderedMap(t *testing.T) {
	base := runtime.NumGoroutine()
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 0; i < 200; i++ {
			in <- i
		}
	}()
	var running, peak atomic.Int64
	fn := func(v int) int {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(time.Duration(rand.Intn(1500)) * time.Microsecond)
		running.Add(-1)
		return v * 2
	}
	i := 0
	for v := range OrderedMap(context.Background(), in, 5, fn) {
		if v != i*2 {
			t.Fatalf("output %d = %d, want %d: results must come out in input order", i, v, i*2)
		}
		i++
	}
	if i != 200 {
		t.Fatalf("got %d results, want 200", i)
	}
	if p := peak.Load(); p > 5 || p < 2 {
		t.Fatalf("peak concurrency %d: want between 2 and 5", p)
	}
	settle(t, base)
}

func TestC5OrderedMapCancel(t *testing.T) {
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	in := make(chan int) // never closes
	go func() {
		for i := 0; ; i++ {
			select {
			case in <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	out := OrderedMap(ctx, in, 4, func(v int) int { return v })
	<-out
	<-out
	cancel()
	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				settle(t, base)
				return
			}
		case <-deadline:
			t.Fatal("output must close after ctx is canceled")
		}
	}
}
