# Go concurrency fundamentals

Answer each question out loud in under a minute, then read the answer. This is
the material that sits under the concurrency patterns you already use, and
it's what "explain how this works" interview questions probe.

References: **C1–C5** are the problems in `problems/concurrency`; **B1–B12**
are the buggy snippets in `problems/concurrency/BUGS.md`.

---

## 1. Goroutines and the scheduler

**What is a goroutine, and how is it different from an OS thread?**
A function running concurrently, scheduled by the Go runtime, not the OS. It
starts with a tiny stack (a few KB) that grows as needed, so you can run
hundreds of thousands. OS threads have fixed, much larger stacks and are
scheduled by the kernel, with costlier context switches.

**How does the scheduler work? (G, M, P)**
- **G** = goroutine. **M** = an OS thread. **P** = a processor slot holding a
  run queue of Gs; there are `GOMAXPROCS` Ps (default: number of CPU cores).
- An M must hold a P to run Go code. Each P has a local queue; idle Ps **steal**
  work from others.
- When a G blocks on a **syscall**, its M blocks too, so the runtime hands the P
  to another M and keeps running other Gs.
- When a G blocks on **network I/O**, it doesn't hold a thread at all: the
  **netpoller** (epoll/kqueue) parks it and wakes it when the socket is ready.
  That's why Go servers handle many connections cheaply.
- When a G blocks on a **channel or mutex**, the runtime parks it and runs
  another G on the same thread.
- Since Go 1.14, long-running loops are **preempted** asynchronously, so one busy
  goroutine can't starve others.

**What does GOMAXPROCS control?**
How many goroutines can execute Go code *at the same moment* (the number of Ps).
Not the number of goroutines, and not the number of threads (blocked syscalls
can create more). In containers, it should match the CPU limit, not the host's
core count.

**Concurrency vs parallelism?**
Concurrency is structuring a program as independent pieces; parallelism is
running them at the same instant. With GOMAXPROCS=1 you still have concurrency
but no parallelism.

---

## 2. Channels

**How does a channel work under the hood?** (See [FUNDAMENTALS.md](FUNDAMENTALS.md).) A
mutex-protected ring buffer plus queues of waiting senders and receivers. Send
hands off directly to a waiting receiver if there is one, otherwise goes into
the buffer, otherwise parks the sender.

**Unbuffered vs buffered?**
- **Unbuffered**: send blocks until a receiver takes it. A synchronization
  point: when the send completes, you know the receiver has the value.
- **Buffered (n)**: send blocks only when the buffer is full. Decouples
  producer and consumer by up to n items. Use it for a known bound (a
  semaphore, a result that must never block like B2), not to "make deadlocks
  go away", which only delays them.

**What happens with each operation?** (memorize this table)

| Operation | nil channel | closed channel | open channel |
|---|---|---|---|
| send `ch <- v` | blocks forever | **panic** | blocks until a receiver or buffer space |
| receive `<-ch` | blocks forever | returns buffered values, then the zero value with `ok == false`, immediately | blocks until a value |
| `close(ch)` | **panic** | **panic** | succeeds; wakes all receivers |

**Who closes a channel?**
The **sender**, and only when no more sends will happen. Never the receiver;
never more than one goroutine. With multiple senders, a coordinator closes it
after a WaitGroup says all senders are done (C3, B3). Closing is a broadcast:
"no more values", not something you must always do; an unclosed channel with
no references is garbage collected.

**What is `select` for, and how does it choose?**
Waits on several channel operations and runs the first one ready. If several are
ready, it picks one **at random** (so no case starves). `default` makes it
non-blocking. A `nil` channel case is never ready, which is how you switch a
case off (the nil-channel trick).

**`for range ch` ends when?** When the channel is closed and drained.

---

## 3. Context

**What is `context.Context` for?**
Carrying a **cancellation signal, a deadline, and request-scoped values** down a
call tree. Cancelling a parent cancels every child. `ctx.Done()` is a channel
that closes on cancel; `ctx.Err()` says why (`Canceled` or `DeadlineExceeded`).

**Rules**
- First parameter, named `ctx`; don't store it in structs.
- Always `defer cancel()` after `WithCancel` / `WithTimeout` (B9).
- Every blocking select in a goroutine should have a `case <-ctx.Done()`.
- Values: only request-scoped data (trace IDs, auth), never optional
  parameters.

---

## 4. The sync package and atomics

| Tool | Use it for |
|---|---|
| `sync.Mutex` | protecting shared state; keep critical sections short; never hold across I/O (B11) |
| `sync.RWMutex` | many readers, rare writers; not automatically faster: it costs more per op |
| `sync.WaitGroup` | wait for N goroutines; `Add` before `go` (B1) |
| `sync.Once` | one-time init, or "record the first error" (C2) |
| `sync.Cond` | rarely needed; channels usually express it better |
| `sync.Pool` | reuse short-lived allocations in hot paths; items can vanish at any GC |
| `sync.Map` | specific cases (keys written once, read often; or disjoint key sets per goroutine); otherwise map + mutex |
| `sync/atomic` (`atomic.Int64`, `atomic.Bool`) | single counters or flags; no compound updates |

**Channel or mutex?**
"Share memory by communicating" is the slogan, but the practical rule is:
**channels for passing ownership of data or signaling events; mutexes for
protecting state that stays in one place** (a cache, a counter, a map). A
mutex-guarded struct is often simpler and faster than a goroutine owning the
state.

---

## 5. The memory model (happens-before)

**What's a data race, precisely?**
Two goroutines access the same variable at the same time, at least one is a
write, and nothing orders them. The result is undefined, not just "the old or
new value" (B10).

**What creates ordering ("happens-before")?**
- A send on a channel happens before the matching receive completes.
- Closing a channel happens before a receive that returns because it's closed.
- `Unlock` happens before the next `Lock` of the same mutex.
- `wg.Done()` happens before `wg.Wait()` returns.
- `once.Do(f)`: f's completion happens before any `Do` returns.
- Starting a goroutine: everything before `go` happens before the goroutine
  starts.

If none of these connect a write and a read, the read may never see the write.

**Race vs deadlock vs leak?**
- **Race**: unordered access; wrong or corrupted results. Find with `-race`.
- **Deadlock**: goroutines waiting on each other forever (B8). If *all* are
  stuck, the runtime crashes with "all goroutines are asleep"; if only some are,
  it just hangs.
- **Leak**: a goroutine blocked forever while the program carries on (B2).
  Memory and goroutine count grow. Find with `runtime.NumGoroutine()`, the
  pprof goroutine profile (`/debug/pprof/goroutine?debug=2`), or `goleak` in
  tests.

---

## 6. Patterns (and when each fits)

| Pattern | Shape | Use when |
|---|---|---|
| Worker pool | N goroutines reading one jobs channel | steady stream of independent jobs; N = cores for CPU-bound |
| Semaphore | buffered channel or `x/sync/semaphore` | cap concurrency without a fixed pool (C2) |
| Pipeline | stage → channel → stage | streaming transforms; each stage owns and closes its output (C1) |
| Fan-out / fan-in | many workers, then Merge | parallelize one stage, recombine (C3) |
| errgroup | `x/sync/errgroup`, `SetLimit` | run N tasks, first error cancels the rest (C2 is this by hand) |
| singleflight | `x/sync/singleflight` | many callers, same key, one in-flight call |
| Per-key lock | keyed mutex | serialize work per entity, parallel across entities (C4) |
| Ordered results | reorder buffer | parallel work, sequential output (C5) |
| Rate limiter | token bucket (`x/time/rate`) | protect downstreams |

**Backpressure**: a bounded channel or semaphore makes producers wait when
consumers fall behind, instead of memory growing until the process dies. Every
queue should have a bound and a decision for "full": block, drop, or reject.

**Graceful shutdown**: on SIGTERM, stop accepting new work
(`server.Shutdown(ctx)`), cancel the root context, let in-flight work finish
within a deadline, then exit.

---

## 7. Questions to practice out loud
- [ ] Walk through what happens, in the runtime, when a goroutine sends on a
      full buffered channel.
- [ ] Why is `close` the sender's job? What breaks if the receiver closes?
- [ ] A service's goroutine count climbs all day. How do you find out why?
- [ ] When would you pick a mutex over a channel? Give an example from real code.
- [ ] How do you cap concurrent outbound calls to a slow downstream at 20?
- [ ] What does GOMAXPROCS do in a container limited to 2 CPUs on a 64-core host?
- [ ] How would you make sure 1,000 requests for the same key only trigger one
      DB call?
- [ ] What's the difference between a deadlock and a goroutine leak?
- [ ] What guarantees that a value written before `wg.Done()` is visible after
      `wg.Wait()`?
