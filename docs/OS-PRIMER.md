# What's under your code: hardware, the kernel, processes, threads

Most backend work happens at the level of services and APIs, where all of this
is handled for you. Interviewers ask about it because it explains *why* things are fast or
slow: why goroutines are cheap, why a slice beats a linked list, why a
container gets throttled, why the second read of a file is fast. You don't need
to be an OS engineer; you need the mental model below and the vocabulary.

---

## 1. The layers

```
 Your Go code                     goroutines (thousands, cheap)
 ───────────────────────────────────────────────────────────────
 Go runtime                       schedules goroutines onto threads (G, M, P)
 ───────────────────────────────────────────────────────────────
 Process                          one per running program: its own memory,
   └ threads                      open files, PID; threads share all of it
 ───────────────────────────────────────────────────────────────
 Kernel (Linux)                   the only code allowed to touch hardware:
                                  schedules threads onto cores, manages memory,
                                  runs drivers, handles syscalls
 ───────────────────────────────────────────────────────────────
 Hardware                         CPU cores + caches, RAM, disk, network card
```

Each layer pretends the one below is simpler than it is. The kernel makes every
process think it has the machine to itself; the Go runtime makes every
goroutine think it has a thread to itself.

---

## 2. The CPU

- A **core** executes one stream of instructions at a time. A 4-core machine can
  truly run 4 things at once; everything else is taking turns.
- **Hyperthreading** (SMT): one physical core presents as 2 logical CPUs, sharing
  its execution units. Helpful when one stream is stalled waiting on memory; not
  2x.
- **Registers**: a handful of tiny, instant storage slots inside the core. The
  "state" of a running thread is mostly its registers plus its stack pointer.
- **Caches**: small, fast memory on the chip between the core and RAM.

| Where the data is | Rough time to read |
|---|---|
| Register | < 1 ns |
| L1 cache (per core, ~32–64 KB) | ~1 ns |
| L2 cache (per core, ~1 MB) | ~4 ns |
| L3 cache (shared, tens of MB) | ~10–40 ns |
| RAM | ~100 ns |
| SSD | ~100 µs (1,000x RAM) |
| Network round trip, same data center | ~500 µs |

- Memory moves into cache in **64-byte cache lines**. Reading one value pulls its
  neighbours in for free.
- **Why a slice beats a linked list for iteration**: slice elements sit next to
  each other, so one cache line serves several elements and the CPU can
  prefetch the next ones. Linked-list nodes are scattered, so each `next` can be
  a ~100 ns trip to RAM. Same Big-O, very different speed.
- **False sharing**: two goroutines updating different variables that happen to
  sit in the same cache line make the cores fight over that line. A real cause
  of "adding cores made it slower."

---

## 3. Memory

- **Virtual memory**: every process sees its own private address space starting
  near 0. The CPU's **MMU** translates virtual addresses to physical RAM using
  **page tables** the kernel maintains. That's how processes are isolated: one
  can't even name another's memory.
- **Pages**: memory is managed in chunks, usually **4 KB**. A process's memory is
  a set of pages, mapped in only when touched.
- **Page fault**: touching a page that isn't in RAM yet. The kernel steps in,
  finds or loads it, then resumes the process. Normal on first use; slow if it
  means reading from disk.
- **TLB**: a small cache of recent address translations. Lots of random memory
  access → TLB misses → slower.
- **Swap**: spilling pages to disk when RAM is full. On servers it's usually off
  or tiny, because swapping makes everything crawl.
- **RSS** (resident set size) = how much RAM a process is actually using right
  now. **VSZ** (virtual size) = how much address space it has reserved, often
  much larger and mostly meaningless. When someone asks about memory usage,
  they mean RSS.
- **OOM killer**: when the machine (or a container's cgroup) runs out of memory,
  the kernel kills a process. In Kubernetes that shows up as `OOMKilled`; in
  `dmesg` as "Out of memory: Killed process".

### Stack vs heap
- **Stack**: per-thread (per-goroutine, in Go), grows and shrinks with function
  calls; local variables live here; freeing is automatic and instant.
- **Heap**: shared, long-lived allocations; in Go, freed by the **garbage
  collector**. Go's compiler decides which via **escape analysis**: if a value
  outlives the function (returned as a pointer, stored in a global, captured by
  a goroutine), it "escapes" to the heap. `go build -gcflags=-m` shows the
  decisions. Fewer heap allocations = less GC work.

---

## 4. The kernel

- The core of the operating system, running in **kernel mode** (privileged: can
  touch hardware and all memory). Your program runs in **user mode** and can't.
- **System call (syscall)**: how a program asks the kernel to do something it
  can't: `open`, `read`, `write`, `mmap` (memory), `socket`, `accept`,
  `epoll_wait`, `clone` (new thread). Each one switches the CPU into kernel mode
  and back, roughly 100 ns to a few µs. That's why buffered I/O (fewer, bigger
  `write` calls) is faster than many tiny writes.
- **Interrupts**: hardware tapping the CPU on the shoulder ("a packet arrived",
  "the disk read finished", "the timer fired"). The timer interrupt is how the
  scheduler gets to take a core back from a thread.
- **Scheduler**: decides which thread runs on which core, for how long (a few
  ms at a time), and switches between them.
- **Drivers**: kernel code that talks to specific hardware (NIC, disk).
- `strace -p <pid>` shows the syscalls a process is making: the fastest way to
  see what a "stuck" process is actually waiting on.

---

## 5. Processes

A **process** is a running program, with:
- its own **virtual address space** (memory isolated from other processes),
- a **PID**,
- **file descriptors**: small integers naming its open files, sockets and
  pipes (0 = stdin, 1 = stdout, 2 = stderr),
- environment variables, a working directory, a user it runs as,
- one or more **threads**.

Lifecycle and terms:
- **fork + exec**: how Unix starts programs. `fork` copies the current process
  (cheaply, sharing pages until one side writes: copy-on-write); `exec` replaces
  the copy's program with a new one.
- **Signals**: small notifications to a process. **SIGTERM** = "please shut
  down" (catchable: do graceful shutdown). **SIGKILL** = "die now" (can't be
  caught; what `kill -9` and the OOM killer send). **SIGINT** = Ctrl-C.
  Kubernetes/ECS send SIGTERM, wait a grace period, then SIGKILL.
- **Exit code**: 0 is success. 137 = 128 + 9, killed by SIGKILL (often OOM).
  143 = 128 + 15, SIGTERM.
- **Zombie**: a process that has exited but whose parent hasn't collected its
  exit status yet. **Orphan**: its parent died first.
- **IPC** (inter-process communication): pipes, Unix sockets, shared memory,
  or just the network. Processes can't share variables; that's the point.
- **Too many open files**: each process has a limit on file descriptors
  (`ulimit -n`, often 1024 by default). A server holding many connections hits
  it; raise the limit, and look for leaked connections (unclosed response
  bodies).

---

## 6. Threads

A **thread** is one stream of execution inside a process.
- Threads in a process **share** its memory, file descriptors and everything
  else. Each thread has its **own stack and registers**.
- Sharing memory is what makes threads fast to communicate, and what makes data
  races possible.
- OS threads are created by the kernel (`clone`), scheduled by the kernel, and
  relatively heavy: a default stack of about 1–8 MB reserved, creation in the
  tens of µs, and a kernel **context switch** to move between them.

### Context switch
Saving one thread's registers and state, loading another's. Costs:

| Switch | Rough cost | Why |
|---|---|---|
| Between processes | several µs | also switches address space; caches and TLB go cold |
| Between threads in one process | ~1–5 µs | kernel involvement; caches partly cold |
| Between goroutines | ~100–200 ns | done in user space by the Go runtime; tiny state |

(Orders of magnitude, not exact numbers. Say "microseconds for threads,
hundreds of nanoseconds for goroutines".)

---

## 7. Where goroutines fit

- Go runs **thousands of goroutines on a few OS threads** (M:N scheduling). The
  runtime is a scheduler *inside your process*, on top of the kernel's.
- A goroutine starts with a **~2 KB stack** that grows when needed, versus
  megabytes for a thread. That's why a goroutine per connection is fine and a
  thread per connection isn't.
- **G, M, P**: G = goroutine, M = OS thread ("machine"), P = a slot with a run
  queue; there are `GOMAXPROCS` Ps, so at most that many goroutines run Go code
  at once.
- **Blocking**:
  - on a channel/mutex: the runtime parks the goroutine and runs another on the
    same thread; the kernel never knows.
  - on network I/O: parked by the **netpoller** (epoll on Linux), no thread
    held.
  - on a blocking syscall (file I/O, cgo): the thread really blocks, so the
    runtime hands its P to another thread so other goroutines keep running.

That's the full answer to "goroutines vs threads": cheaper to create, cheaper
to switch, cheaper to block, scheduled by the runtime in user space.

---

## 8. I/O

- **Blocking I/O**: the thread sleeps in `read` until data arrives. Simple; one
  thread per connection; doesn't scale to 10,000s of connections.
- **Non-blocking I/O + epoll**: one thread asks the kernel "tell me which of
  these 10,000 sockets are ready" (`epoll_wait`) and services only those. This
  is how nginx, Node.js and Go's netpoller handle huge numbers of connections.
  Go hides it: you write blocking-style code, and the runtime uses epoll
  underneath.
- **Page cache**: the kernel keeps recently read file data in spare RAM. The
  second read of a file comes from memory, which is why "free" memory on a Linux
  box is usually low and that's fine (`free -m`: look at "available").
- **Buffering**: `bufio.Writer` collects small writes into one big syscall.
- **CPU-bound vs I/O-bound**: CPU-bound work is limited by cores (more
  goroutines than cores doesn't help). I/O-bound work spends its time waiting,
  so many more concurrent tasks than cores is fine and good.

---

## 9. Containers are just processes

- A container is an ordinary Linux process with:
  - **namespaces**: it sees its own PID list, network interfaces, filesystem
    and hostname (isolation of *what it can see*);
  - **cgroups**: limits on CPU, memory and I/O (isolation of *what it can use*).
- No separate kernel: all containers on a host share the host's kernel. (A VM
  has its own kernel; that's the difference.)
- **CPU limit** = a cgroup quota: e.g. 2 CPUs means 200 ms of CPU time per
  100 ms period. Use more and you're **throttled** (paused until the next
  period), which shows up as latency spikes, not errors.
- **Go gotcha**: before Go 1.25, `GOMAXPROCS` defaulted to the *host's* core
  count, so a 2-CPU container on a 64-core host ran 64 Ps and got throttled.
  The fix was `automaxprocs` or setting `GOMAXPROCS`; Go 1.25 made the runtime
  respect cgroup CPU limits by default. Similarly, set `GOMEMLIMIT` near the
  container's memory limit so the GC works harder before the OOM killer acts.
- **Memory limit** exceeded → OOMKilled (exit code 137).

---

## 10. Seeing it on a Linux box

| Want to see | Command |
|---|---|
| Processes, CPU, memory | `top` / `htop`, `ps aux` |
| One process's threads | `ps -T -p <pid>`, `top -H -p <pid>` |
| Its memory (RSS) | `ps -o pid,rss,vsz,cmd -p <pid>`, `/proc/<pid>/status` |
| Its open files and sockets | `lsof -p <pid>`, `ls /proc/<pid>/fd \| wc -l` |
| What it's waiting on | `strace -p <pid>` |
| System-wide memory, swap, CPU wait | `free -m`, `vmstat 1` |
| Where CPU time goes | `perf top`, or pprof for Go |
| Kernel messages (OOM kills) | `dmesg -T` |
| Number of cores | `nproc` |
| Container limits | `cat /sys/fs/cgroup/cpu.max`, `cat /sys/fs/cgroup/memory.max` |

---

## 11. Questions to answer out loud
- [ ] What's the difference between a process and a thread? What do threads
      in a process share, and what's private to each?
- [ ] Why are goroutines cheaper than threads? (creation, stack, switching,
      blocking)
- [ ] What is a syscall, and why does making fewer of them speed things up?
- [ ] What happens on a context switch, and why is switching processes more
      expensive than switching threads?
- [ ] What's virtual memory for? What's a page fault?
- [ ] Why can iterating a slice be much faster than iterating a linked list
      with the same number of elements?
- [ ] How does one Go process handle 50,000 open connections without 50,000
      threads?
- [ ] A container keeps getting killed with exit code 137. What's happening and
      what do you check?
- [ ] A Go service in a 2-CPU container has latency spikes under load. What
      might be going on?
- [ ] Stack vs heap in Go: who decides, and why does it matter?
- [ ] SIGTERM vs SIGKILL, and what your service should do on SIGTERM.
