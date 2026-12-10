# Fundamentals: the warm-up questions

These are the "basics" questions interviewers often use to warm up before a
design round. They aren't trivia: each one checks how far down the stack you
can go, and they usually connect to the job itself (UDP is how voice and video
travel; Linux and Go internals come up for backend roles). Aim for a 30-second
answer for each, plus one sentence on where it matters in real systems.

When you don't know: reason out loud from what you do know, say what you'd
check and how, and tie it back to the system. "I haven't looked at the runtime
source, but here's how it has to work for X to be true..." scores far better
than a blank.

---

## Five common warm-up questions

### TCP vs UDP
- **TCP**: connection set up first (3-way handshake: SYN, SYN-ACK, ACK).
  Reliable and ordered: lost packets are retransmitted, out-of-order ones are
  reassembled. Flow and congestion control. A byte stream, no message
  boundaries. Cost: latency, and head-of-line blocking (one lost packet stalls
  everything behind it).
- **UDP**: no connection, no guarantees. Each datagram stands alone; it can be
  lost, duplicated or reordered. Very low overhead and latency. Message
  boundaries are kept.
- **Where it matters**: voice uses RTP over UDP because a late packet is
  useless; retransmitting it adds delay, so receivers use a jitter buffer and
  conceal the gap instead (S4 in problems/streams). DNS, games and video also use UDP.
  QUIC/HTTP/3 builds its own reliability on top of UDP to avoid TCP's
  head-of-line blocking. Web traffic, APIs, databases and SIP signaling over
  TLS use TCP.

### Search for a word in a file (terminal)
```
grep -n "word" file.log          # matching lines, with line numbers
grep -rn "word" ./dir            # recursive
grep -rnw "word" ./dir           # whole word only
grep -i / -c / -l / -v           # ignore case / count lines / file names only / invert
grep -o "word" file | wc -l      # count occurrences, not lines
tail -f app.log | grep ERROR     # follow a live log
rg "word"                        # ripgrep: faster, respects .gitignore
```
grep streams the file, so it handles files far larger than memory.

### CLI tool: fetch a URL, scan it, return the keywords
Break it into stages and name the data structure at each:
1. **Fetch**: `http.Client` with a timeout; cap the body with
   `io.LimitReader` so a huge page can't exhaust memory; check status code.
2. **Extract text**: parse HTML with `golang.org/x/net/html`'s tokenizer,
   streaming, skipping `<script>` and `<style>`. Keep only text nodes.
3. **Tokenize**: lowercase; split on non-letters with `strings.FieldsFunc`.
4. **Filter**: drop stopwords (a `map[string]struct{}` set: "the", "and", ...)
   and very short tokens.
5. **Count**: `map[string]int`. O(n) over tokens.
6. **Top k**: a min-heap of size k, O(n log k), or sort the map entries,
   O(m log m). Return the top keywords.

"Which search tool?" depends on the question:
- Find frequent words: hash map counting (above).
- Check for a known list of keywords: put them in a set, check each token, O(1)
  per token.
- One substring: `strings.Contains` / `strings.Index`.
- Many patterns or phrases at once: Aho-Corasick (one pass for all patterns).
- Searching many documents repeatedly: build an inverted index
  (word -> list of document IDs), which is what search engines do.

Follow-ups to mention: robots.txt and rate limiting, following links (BFS with
a visited set and a depth limit), worker pool for multiple URLs, encoding.

### Optimal CPU and memory for a function on one machine
1. **Measure first**: `go test -bench . -benchmem` (time and allocations per
   op), `pprof` for CPU and heap profiles. Don't guess.
2. **CPU-bound or I/O-bound?**
   - CPU-bound (parsing, hashing, analysis): about one worker per core,
     `runtime.NumCPU()`. More workers just add context switching.
   - I/O-bound (network, disk): many more concurrent tasks than cores, capped
     with a semaphore or worker pool so you don't open unbounded connections.
3. **Memory estimate**: per-task working set x max concurrency + baseline.
   Stream instead of loading whole inputs; bound buffers and queues.
4. **Reduce allocations**: preallocate slices (`make([]T, 0, n)`), reuse
   buffers, `sync.Pool` for hot short-lived objects.
5. **Limits**: `GOMAXPROCS`, `GOMEMLIMIT` to match the container's limits.
6. **Linux tools**: `top`/`htop`, `vmstat 1`, `free -m`,
   `/usr/bin/time -v` (max resident memory), `pidstat`.

### How channels work under the hood
A channel is a runtime struct (`hchan`) with:
- a **circular buffer** for buffered channels (the ring buffer you just
  learned: `buf`, `sendx`, `recvx`, `qcount`),
- a **mutex** guarding it,
- two **wait queues** of parked goroutines: `sendq` and `recvq`,
- a `closed` flag.

Send `ch <- v`:
1. Lock.
2. If a receiver is waiting, copy `v` **directly to that goroutine** and wake
   it (skips the buffer).
3. Else if the buffer has space, copy into the buffer at `sendx`.
4. Else park the sender on `sendq` until a receiver arrives.

Receive is the mirror. An **unbuffered** channel has no buffer, so every send
waits for a receiver: a rendezvous. **Close** wakes every waiting receiver
(they get the zero value and `ok == false`); sending on a closed channel
panics. A **nil** channel blocks forever (the nil-channel trick in `select`).
`select` locks all involved channels and picks a ready case at random, so no
case starves.

One-liner: "A channel is a mutex-protected ring buffer plus queues of waiting
goroutines; the scheduler parks and wakes goroutines instead of spinning."

---

## Study list, in priority order

### 1. Networking
- [ ] TCP vs UDP; the TCP handshake; why voice uses UDP
- [ ] What happens when you type a URL: DNS, TCP, TLS handshake, HTTP request
- [ ] HTTP/1.1 vs HTTP/2 vs HTTP/3; keep-alive and connection pooling
- [ ] WebSockets: the HTTP upgrade, long-lived connections, why load balancing
      them is different
- [ ] gRPC basics: HTTP/2, protobuf, streaming
- [ ] L4 vs L7 load balancers
- [ ] Status codes: 4xx (caller's fault, don't retry) vs 5xx (retry with
      backoff), 429 (back off), timeouts

### 2. Linux
- [ ] grep, find, awk, sort | uniq -c | sort -rn | head, wc, head, tail -f
- [ ] ps, top/htop, kill, signals: SIGTERM (graceful) vs SIGKILL
- [ ] What's using a port: `ss -ltnp` or `lsof -i :8080`
- [ ] Disk and memory: `df -h`, `du -sh`, `free -m`
- [ ] `curl -v`, `dig`, `journalctl -u service`
- [ ] File descriptors and "too many open files"; `ulimit -n`
- [ ] `strace -p` to see what a stuck process is doing

### 3. Go runtime and concurrency (see docs/CONCURRENCY.md)
- [ ] Channel internals (above)
- [ ] Goroutines vs threads; the scheduler's G, M, P; GOMAXPROCS
- [ ] Mutex vs RWMutex vs atomic; when a channel beats a mutex
- [ ] Deadlocks, races, the race detector; context cancellation
- [ ] Slices: backing array, len vs cap, append reallocation, aliasing
- [ ] Maps: hashing into buckets, not safe for concurrent writes, random order
- [ ] Stack vs heap, escape analysis, the GC (and GOMEMLIMIT)

### 4. Performance reasoning
- [ ] Big-O vs real cost: allocations, cache locality (slice beats linked list
      for iteration), syscalls
- [ ] CPU-bound vs I/O-bound; sizing worker pools
- [ ] Streaming vs loading; bounded queues and backpressure
- [ ] Profiling with pprof; benchmarks with -benchmem

### 5. Data structures in the standard library
- [ ] `container/list` (LRU), `container/heap` (top-k, scheduling),
      ring buffers, `sort`/`slices`, `strings.Builder`

---

## How to practice
Say each answer out loud in under a minute, then add the "where it matters"
sentence. If you can't, that's the one to look up.

---

## More areas to cover

### 6. Back-of-envelope numbers (orders of magnitude, memorize these)
- [ ] Memory read ~100 ns; SSD random read ~100 µs; HDD seek ~10 ms
- [ ] Round trip inside a data center ~0.5 ms; same region across zones ~1–2 ms;
      cross-continent ~100–150 ms
- [ ] 1 GB/s ≈ reading 1 MB in ~1 ms; a 1 Gbps link ≈ 125 MB/s
- [ ] Seconds per day ≈ 86,400 (≈ 10^5); powers of two: 2^10 ≈ 1K, 2^20 ≈ 1M,
      2^30 ≈ 1G
- [ ] Use them to sanity-check a design: "800 MB/s won't fit through one box's
      1 Gbps NIC"

### 7. Distributed systems
- [ ] Distributed lock pitfalls: a lock with a TTL can expire while the holder
      is paused (GC, network), so two holders run at once. Fix: fencing tokens
      (a counter the downstream store checks), or design for idempotency
- [ ] Idempotency keys; at-least-once vs exactly-once (exactly-once is really
      at-least-once + dedupe)
- [ ] Retries: exponential backoff with jitter; retry budgets; circuit breakers
- [ ] Timeouts everywhere; the caller's deadline propagated with `context`
- [ ] Consistency: strong vs eventual; CAP in one sentence; read-your-writes
- [ ] Replication lag on read replicas; leader election (what etcd/ZooKeeper
      give you, not Raft details)
- [ ] Clocks: no global clock; NTP skew; why event time and logical ordering
      matter
- [ ] Consistent hashing (how keys move when a node is added)

### 8. Databases
- [ ] Indexes: B-tree, why they speed reads and slow writes; composite index
      column order; covering index
- [ ] Transactions, ACID, isolation levels (read committed vs repeatable read vs
      serializable) and the anomalies each prevents
- [ ] N+1 queries; connection pooling; `EXPLAIN`
- [ ] SQL vs NoSQL (DynamoDB: partition key design, hot partitions, GSIs)
- [ ] Sharding vs replication; pagination (offset vs cursor)

### 9. Caching
- [ ] Cache-aside vs write-through vs write-behind
- [ ] TTLs, invalidation, stale reads
- [ ] Thundering herd / cache stampede: request coalescing (singleflight), jittered TTLs
- [ ] Redis: data structures (strings, hashes, sorted sets for leaderboards and
      time windows), `SET key val NX PX ttl`, single-threaded command execution

### 10. Messaging
- [ ] Queue (SQS: each message to one consumer, deleted after) vs log
      (Kinesis/Kafka: retained, replayable, many consumer groups)
- [ ] Ordering guarantees (per partition only); consumer groups; dead-letter
      queues; poison messages; backpressure and lag metrics

### 11. Containers and Kubernetes
- [ ] What a container is: Linux namespaces (isolation) + cgroups (limits)
- [ ] Pod, Deployment, Service, Ingress, ConfigMap/Secret
- [ ] Liveness vs readiness probes; resource requests vs limits; OOMKilled
- [ ] Horizontal Pod Autoscaler; rolling deploys
- [ ] If you know AWS ECS: task ≈ pod, service ≈ deployment + service, task
      definition ≈ pod spec

### 12. Security
- [ ] Authentication vs authorization; OAuth2 / OIDC / JWT (what's signed, what
      isn't encrypted)
- [ ] TLS vs mTLS; hashing vs encryption; password hashing (bcrypt/argon2)
- [ ] OWASP basics: SQL injection, XSS, CSRF, **SSRF** (the URL-fetching CLI above:
      block internal IPs like 169.254.169.254 and private ranges)
- [ ] Secrets management; least privilege; tenant isolation

### 13. Observability
- [ ] Logs vs metrics vs traces, and when each answers the question
- [ ] RED (rate, errors, duration) for services; USE (utilization, saturation,
      errors) for resources
- [ ] Percentiles: why p99 matters and averages lie; SLI / SLO / error budget
- [ ] Cardinality: why tenant ID as a metric label can blow up cost

### 14. More Go fundamentals
- [ ] Interfaces: a nil pointer inside an interface is not a nil interface
- [ ] Strings are bytes; `range` over a string yields runes (UTF-8); `len` is
      bytes, not characters (matters for the keyword CLI)
- [ ] `defer` order (LIFO) and argument evaluation time; panic and recover
- [ ] `net/http`: one goroutine per request; server and client timeouts;
      always close response bodies; graceful shutdown with `Shutdown(ctx)`
- [ ] The netpoller: goroutines blocking on network I/O don't block OS threads
      (epoll under the hood), which is why Go handles many connections cheaply
- [ ] Generics basics; `errors.Is` / `errors.As` / `%w`

### 15. OS basics
- [ ] Process vs thread; context switch cost; virtual memory and paging
- [ ] The page cache (why a second read of a file is fast)
- [ ] Blocking vs non-blocking I/O; epoll; file descriptors
- [ ] Stack vs heap; what OOM looks like on Linux (`dmesg`, OOM killer)
