// Package concurrency: five Go concurrency problems.
//
// Every test runs with -race and checks for goroutine leaks. For each one, say
// out loud before coding: who owns each channel (who closes it), how every
// goroutine exits (normal end AND cancellation), and where it could block.
//
// Run one: go test -race -count=5 -run TestC2 ./problems/concurrency/
package concurrency

import "context"

// C1 (pipeline stages). Generate emits 1..n. Square emits the square of each
// input. Sum adds everything until its input closes. Every stage must stop
// promptly when ctx is canceled, without leaking a goroutine blocked on a send.
// If ctx is canceled, Sum returns ctx.Err(), even if its input also closes.
func Generate(ctx context.Context, n int) <-chan int {
	panic("TODO")
}

func Square(ctx context.Context, in <-chan int) <-chan int {
	panic("TODO")
}

func Sum(ctx context.Context, in <-chan int) (int, error) {
	panic("TODO")
}

// C2 (bounded parallelism + first error, like errgroup with SetLimit). Run fn
// on every item with at most limit calls in flight. Return results in input
// order. On the first error: cancel the ctx passed to the other calls, stop
// starting new ones, wait for in-flight calls to return, and return that first
// error (not context.Canceled). Build it with the standard library only.
func ForEachLimit(ctx context.Context, items []int, limit int, fn func(context.Context, int) (int, error)) ([]int, error) {
	panic("TODO")
}

// C3 (fan-in). Merge forwards every value from every input onto one output
// channel, in any order, and closes the output once all inputs are closed. If
// ctx is canceled, it closes the output promptly even though inputs are still
// open, and leaves no goroutine behind.
func Merge(ctx context.Context, chans ...<-chan int) <-chan int {
	panic("TODO")
}

// C4 (per-key locking). Lock(key) blocks until no one else holds that key and
// returns the unlock function. Different keys never wait on each other. Keys
// nobody holds or waits for must be removed (Len reports how many keys are
// tracked), or memory grows with every key ever seen. This is the single-machine
// version of "requests for the same key wait for existing work".
type KeyedMutex struct {
}

func NewKeyedMutex() *KeyedMutex {
	panic("TODO")
}

func (k *KeyedMutex) Lock(key string) (unlock func()) {
	panic("TODO")
}

func (k *KeyedMutex) Len() int {
	panic("TODO")
}

// C5 (parallel work, ordered output). Apply fn to every value from in using at
// most workers concurrent calls, but emit results in the same order the inputs
// arrived (a reorder buffer, like the jitter buffer). Close the output when in
// closes and all results are sent; on ctx cancel, close it promptly and leak
// nothing.
func OrderedMap(ctx context.Context, in <-chan int, workers int, fn func(int) int) <-chan int {
	panic("TODO")
}
