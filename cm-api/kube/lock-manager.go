package kube

import "sync"

type LockManager[K comparable] struct {
	mu    sync.Mutex
	locks map[K]*lockEntry
}

type lockEntry struct {
	mu       sync.Mutex
	refCount int
}

func NewLockManager[K comparable]() *LockManager[K] {
	return &LockManager[K]{
		locks: make(map[K]*lockEntry),
	}
}

func (lm *LockManager[K]) Lock(id K) {
	lm.mu.Lock()

	entry, exists := lm.locks[id]
	if !exists {
		entry = &lockEntry{}
		lm.locks[id] = entry
	}
	entry.refCount++

	lm.mu.Unlock()

	// Wait on the per-ID mutex
	entry.mu.Lock()
}

func (lm *LockManager[K]) Unlock(id K) {
	lm.mu.Lock()

	entry, exists := lm.locks[id]
	if !exists {
		lm.mu.Unlock()
		panic("unlock of unknown lock id")
	}

	entry.refCount--
	if entry.refCount == 0 {
		delete(lm.locks, id)
	}

	lm.mu.Unlock()

	entry.mu.Unlock()
}
