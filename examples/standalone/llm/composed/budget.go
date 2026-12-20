package main

import "sync"

// A local admission limit for one operation. Estimates are upper bounds.
// Unreported usage remains held until reconciled by the application.
type budget struct {
	mu                                      sync.Mutex
	available, reserved, confirmed, unknown int64
}

func (b *budget) reserve(bound int64) (settle func(*int64), ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if bound <= 0 || bound > b.available {
		return nil, false
	}
	b.available -= bound
	b.reserved += bound
	var once sync.Once
	return func(actual *int64) {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.reserved -= bound
			if actual == nil || *actual < 0 {
				b.unknown += bound
				return
			}
			b.confirmed += *actual
			b.available += bound - *actual
		})
	}, true
}
