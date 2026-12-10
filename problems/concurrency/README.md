# Concurrency: Go goroutines, channels and sync

Three parts:
1. [`docs/CONCURRENCY.md`](../../docs/CONCURRENCY.md): the fundamentals, written as
   questions to answer out loud.
2. `concurrency.go`: five build problems (tests use `-race` and check for leaked
   goroutines).
3. `BUGS.md`: twelve buggy snippets; answers in
   `solutions/concurrency/BUG-ANSWERS.md`.

| # | Problem | What it tests | Complexity to state |
|---|---|---|---|
| C1 | Pipeline: Generate, Square, Sum | stage ownership, closing, cancellation, no leaks | O(n) work; O(1) memory per stage (unbuffered channels) |
| C2 | ForEachLimit | semaphore, WaitGroup, first-error cancel (errgroup by hand) | O(n) calls, at most `limit` in flight; O(n) results |
| C3 | Merge | fan-in, closing the output exactly once | O(total values); one goroutine per input |
| C4 | KeyedMutex | per-key locking with cleanup ("requests for the same key wait for existing work") | O(1) per Lock/unlock; memory O(keys currently held or awaited) |
| C5 | OrderedMap | bounded workers + reorder buffer | O(n) calls, at most `workers` in flight; O(workers) buffered results |

Run one: `go test -race -count=5 -run TestC3 ./problems/concurrency/`
(`-count=5` runs it several times; concurrency bugs are often intermittent.)

## Before coding each one, say:
- Who **owns** each channel, and who closes it?
- How does **every** goroutine exit, both on the normal path and on cancel?
- Where can it **block**, and what unblocks it?

<details>
<summary>Hints (one per problem)</summary>

- **C1**: each stage: `out := make(chan int)`, a goroutine that `defer
  close(out)`, and every send is a `select` with `case <-ctx.Done(): return`.
  In `Sum`, a closed input doesn't tell you *why* it closed: upstream stages
  close on cancel too, so check `ctx.Err()` when it closes.
- **C2**: a buffered channel of size `limit` is a semaphore: send to acquire,
  receive to release. Wrap ctx with `context.WithCancel`; on the first error,
  record it once (`sync.Once`) and call `cancel`. Stop the launch loop when ctx
  is done. `wg.Wait()` before returning. Each goroutine writes only its own
  `results[i]`, so no lock is needed for the slice.
- **C3**: one goroutine per input forwards values (both the receive and the
  send select on `ctx.Done()`), plus one goroutine that does `wg.Wait()` then
  `close(out)`. That last goroutine is the "single closer".
- **C4**: a global mutex guards `map[string]*entry`; each entry has its own
  mutex and a reference count of holders + waiters. Lock: under the global
  lock, get or create the entry and increment refs; release the global lock;
  then lock the entry's mutex (never wait on an entry while holding the global
  lock). Unlock: unlock the entry, then under the global lock decrement refs and
  delete at zero.
- **C5**: for each input, create a result channel with buffer 1 and push it onto
  an `order` channel *in input order*, then start the work in a goroutine that
  writes into it. A second goroutine reads `order` one at a time and waits on
  each result channel: that's what restores the order. A semaphore of size
  `workers` bounds the in-flight work.
</details>
