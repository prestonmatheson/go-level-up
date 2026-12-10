# Bug hunt answers

**B1: `wg.Add` inside the goroutine.** `wg.Wait()` can run before any goroutine
has called `Add`, see a count of zero, and return immediately while fetches are
still running. Fix: call `wg.Add(1)` (or `wg.Add(len(urls))`) **before** `go`.

**B2: goroutine leak on timeout.** `ch` is unbuffered. After the timeout fires,
nobody ever receives, so the goroutine blocks forever on `ch <-`: one leaked
goroutine per timeout, which under load is a slow memory leak. Fix: `make(chan
string, 1)` so the send always completes, and pass a `ctx` into `slowCall` so
the work itself stops.

**B3: every worker closes the channel.** The first worker to finish closes
`results`; the second panics with "close of closed channel", and any worker
still sending panics with "send on closed channel". Rule: **only the sender
closes, and only once.** Fix: a `WaitGroup` for the workers plus one extra
goroutine: `go func() { wg.Wait(); close(results) }()`.

**B4: concurrent map writes.** Not just a data race: the Go runtime detects it
and crashes the whole program with `fatal error: concurrent map writes` (which
`recover` can't catch). Fix: a mutex around the map, or per-goroutine maps
merged at the end (S8 in problems/streams), or don't spawn a goroutine per word at all; this
work is too small to be worth it.

**B5: value receiver copies the mutex.** `func (c Counter)` gets a copy of the
struct, so it locks a copy of the mutex and increments a copy of `n`; the
original never changes. `go vet` reports "passes lock by value". Fix: pointer
receiver, `func (c *Counter) Inc()`. Rule: types containing a `sync.Mutex`
must not be copied after first use.

**B6: busy loop.** With `default`, the `select` never blocks: when `events` is
empty it spins at 100% CPU. Fix: remove `default` so it blocks until an event
(add a `case <-ctx.Done(): return` so it can stop). `default` is for "try once,
don't wait", not for loops.

**B7: channel never closed.** `range jobs` only ends when `jobs` is closed. The
producer never closes it, so after the last job the main goroutine blocks
forever. If nothing else is running: `fatal error: all goroutines are asleep -
deadlock!`. In a server, it just hangs. Fix: `defer close(jobs)` in the
producer.

**B8: lock-ordering deadlock.** Goroutine 1 holds `a` and waits for `b`;
goroutine 2 holds `b` and waits for `a`. Neither can proceed. Fix: always lock
in a consistent global order (for example by account ID, lowest first), or use
one lock for both. This is the classic deadlock interview question.

**B9: cancel function discarded.** The timer and context resources aren't
released until the timeout fires, even if the call returns in 1 ms. Under load
that's a lot of live timers. `go vet` reports it (lostcancel). Fix:
`ctx, cancel := context.WithTimeout(...)` then `defer cancel()`.

**B10: unsynchronized flag.** A data race: there's no happens-before between
the write and the reads, so the compiler is allowed to read `done` once and
loop forever, and the race detector flags it. It also spins the CPU. Fix: close
a channel (`done := make(chan struct{})`, `close(done)`, `<-done`), or a
`sync.WaitGroup`, or `atomic.Bool` if you truly need polling.

**B11: holding the lock during I/O.** Every `Get`, including cache hits for
other keys, waits behind one 50 ms DB call. Throughput collapses to about 20
requests a second. Fix: release the lock before the slow call, re-lock to
store; and to stop many callers fetching the same missing key at once, use
singleflight (`golang.org/x/sync/singleflight`) or a per-key lock (C4). Use `sync.RWMutex` if
reads dominate.

**B12: loop variable capture.** Before Go 1.22, `i` was one variable shared by
every iteration, so the goroutines usually printed `3 3 3` (whatever `i` was
when they ran). Since Go 1.22 each iteration gets its own `i`, so it prints 0,
1, 2 **in some order**, and may print nothing at all if `main` exits first,
because nothing waits for the goroutines. The fix for the old behaviour was
`i := i` or passing `i` as an argument; the fix for "nothing waits" is a
`WaitGroup`. This repo targets Go 1.22, so the second point is the live one.
