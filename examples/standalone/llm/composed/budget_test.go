package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSharedBudget(t *testing.T) {
	b := budget{available: 10}
	var n atomic.Int32
	var tasks sync.WaitGroup
	for range 12 {
		tasks.Go(func() {
			settle, ok := b.reserve(6)
			if !ok {
				return
			}
			n.Add(1)
			settle(nil)
			settle(nil)
		})
	}
	tasks.Wait()
	if n.Load() != 1 || b.available != 4 || b.unknown != 6 || b.confirmed != 0 || b.reserved != 0 {
		t.Fatal("unknown usage lost")
	}
	settle, ok := b.reserve(4)
	if !ok {
		t.Fatal("unused budget unavailable")
	}
	actual := int64(2)
	settle(&actual)
	settle(&actual)
	if b.available != 2 || b.confirmed != 2 || b.unknown != 6 || b.reserved != 0 {
		t.Fatal("settlement mismatch")
	}
}
