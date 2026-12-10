// Package concurrency: reference solutions. Each comment names how every
// goroutine exits, which is the part that matters most.
package concurrency

import (
	"context"
	"sync"
)

// C1 Pipeline. Each stage owns and closes its output channel, and every
// send selects on ctx.Done(), so cancellation never leaves a goroutine
// blocked on a send. Sum checks ctx.Err() when its input closes, because
// upstream stages also close their outputs on cancel.
func Generate(ctx context.Context, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func Square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- v * v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func Sum(ctx context.Context, in <-chan int) (int, error) {
	total := 0
	for {
		select {
		case v, ok := <-in:
			if !ok {
				if err := ctx.Err(); err != nil {
					return 0, err // upstream closed BECAUSE of cancel
				}
				return total, nil
			}
			total += v
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
}

// C2 ForEachLimit. A buffered channel of size limit is the semaphore; the
// first error is recorded once (sync.Once) and cancels the shared ctx; the
// launch loop stops on cancel; wg.Wait() before returning. Each goroutine
// writes only its own results[i], so the slice needs no lock.
func ForEachLimit(ctx context.Context, items []int, limit int, fn func(context.Context, int) (int, error)) ([]int, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]int, len(items))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	var once sync.Once
	var firstErr error
loop:
	for i, it := range items {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		if ctx.Err() != nil {
			<-sem
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			v, err := fn(ctx, it)
			if err != nil {
				once.Do(func() { firstErr = err; cancel() })
				return
			}
			results[i] = v
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// C3 Merge. One forwarding goroutine per input (receive and send both select
// on ctx.Done()), plus one goroutine that waits for all of them and closes
// the output: the single closer.
func Merge(ctx context.Context, chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, c := range chans {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case v, ok := <-c:
					if !ok {
						return
					}
					select {
					case out <- v:
					case <-ctx.Done():
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	return out
}

// C4 KeyedMutex. A global mutex guards a map of per-key entries; each entry
// has its own mutex and a count of holders + waiters. Never wait on a key's
// mutex while holding the global one. Delete the entry when the count hits 0.
type entry struct {
	mu   sync.Mutex
	refs int
}

type KeyedMutex struct {
	mu   sync.Mutex
	keys map[string]*entry
}

func NewKeyedMutex() *KeyedMutex { return &KeyedMutex{keys: map[string]*entry{}} }

func (k *KeyedMutex) Lock(key string) func() {
	k.mu.Lock()
	e, ok := k.keys[key]
	if !ok {
		e = &entry{}
		k.keys[key] = e
	}
	e.refs++
	k.mu.Unlock()
	e.mu.Lock()
	return func() {
		e.mu.Unlock()
		k.mu.Lock()
		if e.refs--; e.refs == 0 {
			delete(k.keys, key)
		}
		k.mu.Unlock()
	}
}

func (k *KeyedMutex) Len() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return len(k.keys)
}

// C5 OrderedMap. For each input, a result channel (buffer 1) is queued on
// order in input order and the work runs in its own goroutine; a second
// goroutine reads order one at a time, which restores the order. A semaphore
// of size workers bounds in-flight work. Buffered result channels mean
// workers never block, even after cancel.
func OrderedMap(ctx context.Context, in <-chan int, workers int, fn func(int) int) <-chan int {
	out := make(chan int)
	order := make(chan chan int, workers)
	sem := make(chan struct{}, workers)
	go func() {
		defer close(order)
		for {
			var v int
			var ok bool
			select {
			case v, ok = <-in:
				if !ok {
					return
				}
			case <-ctx.Done():
				return
			}
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			r := make(chan int, 1)
			select {
			case order <- r:
			case <-ctx.Done():
				<-sem
				return
			}
			go func() {
				r <- fn(v)
				<-sem
			}()
		}
	}()
	go func() {
		defer close(out)
		for r := range order {
			select {
			case v := <-r:
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
