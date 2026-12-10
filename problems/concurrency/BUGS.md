# Concurrency bug hunt

Each snippet has one main bug. For each, say out loud in under a minute:
**what's wrong, what actually happens at runtime, and the fix.** Then check
`solutions/concurrency/BUG-ANSWERS.md`. These are the "fundamentals" questions
in code form; an interviewer can turn any of them into "what does this print" or
"why does it hang".

## B1
```go
var wg sync.WaitGroup
for _, u := range urls {
	go func() {
		wg.Add(1)
		defer wg.Done()
		fetch(u)
	}()
}
wg.Wait()
```

## B2
```go
func fetchWithTimeout() (string, error) {
	ch := make(chan string)
	go func() { ch <- slowCall() }()
	select {
	case r := <-ch:
		return r, nil
	case <-time.After(time.Second):
		return "", errTimeout
	}
}
```

## B3
```go
results := make(chan int)
for w := 0; w < 4; w++ {
	go func() {
		defer close(results)
		for j := range jobs {
			results <- process(j)
		}
	}()
}
for r := range results {
	total += r
}
```

## B4
```go
counts := map[string]int{}
var wg sync.WaitGroup
for _, word := range words {
	wg.Add(1)
	go func() {
		defer wg.Done()
		counts[word]++
	}()
}
wg.Wait()
```

## B5
```go
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}
```

## B6
```go
for {
	select {
	case v := <-events:
		handle(v)
	default:
	}
}
```

## B7
```go
jobs := make(chan Job)
go func() {
	for _, j := range pending {
		jobs <- j
	}
}()
for j := range jobs {
	run(j)
}
fmt.Println("all done")
```

## B8
```go
func transfer(from, to *Account, amt int) {
	from.mu.Lock()
	defer from.mu.Unlock()
	to.mu.Lock()
	defer to.mu.Unlock()
	from.balance -= amt
	to.balance += amt
}

// called concurrently: transfer(a, b, 10) and transfer(b, a, 5)
```

## B9
```go
func handle(r *http.Request) error {
	ctx, _ := context.WithTimeout(r.Context(), 2*time.Second)
	return callDownstream(ctx)
}
```

## B10
```go
var done bool

go func() {
	work()
	done = true
}()

for !done {
}
fmt.Println("finished")
```

## B11
```go
func (c *Cache) Get(key string) (Value, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.items[key]; ok {
		return v, nil
	}
	v, err := fetchFromDB(key) // ~50 ms network call
	if err != nil {
		return Value{}, err
	}
	c.items[key] = v
	return v, nil
}
```

## B12
```go
for i := 0; i < 3; i++ {
	go func() {
		fmt.Println(i)
	}()
}
```
Two questions for this one: what did it print before Go 1.22, and what does
it print now?
