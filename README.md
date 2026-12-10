# go-level-up

Practice problems and study notes for leveling up on algorithms, data
structures, Go concurrency, systems fundamentals and system design, aimed at
backend engineers preparing for senior-level interviews.

Every problem is a Go stub with tests. Write your solution, run the tests, and
compare with the reference solution afterwards. Each problem lists the time and
space complexity to aim for.

## What's inside

```
problems/                  stubs + tests: your workspace
  patterns/     P1–P12     one problem per common pattern (map, window, prefix sums, binary search, DP, …)
  streams/      S1–S9      algorithms in the shape stream-processing systems need
  structures/   D1–D10     linked lists, trees, tries, intervals, graphs, DP, heaps
  concurrency/  C1–C5      goroutines, channels, cancellation, leaks; plus BUGS.md (12 bug hunts)
solutions/                 tested reference solutions with complexity notes
docs/
  PATTERNS.md              how each pattern works, with worked examples
  BIG-O.md                 Big-O basics, a growth chart, and the complexity of every problem here
  CONCURRENCY.md           Go concurrency fundamentals as questions to answer out loud
  OS-PRIMER.md             hardware, the kernel, processes, threads, and where goroutines fit
  FUNDAMENTALS.md          common warm-up questions (TCP vs UDP, grep, channels, …) and a study checklist
  SYSTEM-DESIGN.md         how to drive a system design interview, practice prompts, a scoring rubric
```

## Getting started

You need Go 1.22 or newer.

```sh
git clone <this repo>
cd go-level-up
go test -run TestP1 ./problems/patterns/        # run one problem's tests
go test -race -run TestC2 ./problems/concurrency/
```

Each unsolved stub panics with `TODO`, so run problems one at a time with
`-run` rather than `go test ./...`. To check the reference solutions all pass:

```sh
go test -race ./solutions/...
```

Each problem folder has a README with a table of problems, patterns, target
complexity and time boxes, plus one hidden hint per problem.

## How to practice

For every problem, out loud (or written as a comment), **before coding**:

1. **Restate** the problem and work the example by hand.
2. **Brute force** in one sentence, with its time and space.
3. **Name the pattern** and the better time and space.
4. **Code it**, then trace one test case by hand.
5. **State the final complexity** without being asked.

Then:
- **Time-box it.** Stuck after 10 minutes? Code the brute force, get it
  passing, then open one hint.
- **Don't open `solutions/` until your tests pass** (or the time box is up).
  Then compare: is theirs simpler? Different complexity? Why?
- **Redo cold.** A problem is learned when you can solve it a few days later,
  without hints, in under 20 minutes.

## A suggested order

| Week | Problems | Reading |
|---|---|---|
| 1 | P1–P5, D1–D3 | PATTERNS §1–6, BIG-O |
| 2 | P6–P12, S1–S4, C1–C2 | PATTERNS §7–11, CONCURRENCY §1–4, OS-PRIMER §1–7 |
| 3 | S5–S9, D4–D10, C3–C5, BUGS.md | PATTERNS §12–14, CONCURRENCY §5–7, FUNDAMENTALS |
| 4 | Cold redos of anything that took more than one hint | SYSTEM-DESIGN: run prompts 1–5 |

## Practicing with friends

- **Mock interviews:** one person reads a problem aloud and stays quiet except
  for clarifying answers; the other solves it talking out loud. Swap. For system
  design, use the prompts and rubric in `docs/SYSTEM-DESIGN.md`.
- **Keep your attempts separate:** work on your own branch, or in a copy of a
  problem folder (for example `attempts/<your-name>/patterns/`), so `problems/`
  stays clean for the next person.
- **Compare approaches:** after everyone has solved a problem, compare
  solutions and complexity. Two correct answers with different trade-offs is
  the most useful discussion there is.
