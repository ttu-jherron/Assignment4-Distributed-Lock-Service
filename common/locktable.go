package common

import (
    "sync"
)

type LockWaiter struct {
    client string
    ch     chan bool
}

type LockState struct {
    owner   string
    waiting []LockWaiter
    Value string
}

type LockTable struct {
    mu    sync.Mutex
    locks map[string]*LockState
}

func NewLockTable() *LockTable {
    return &LockTable{
        locks: make(map[string]*LockState),
    }
}

// Lock will block until the caller can acquire the lock.
func (lt *LockTable) Lock(resource string, client string) chan bool {
    lt.mu.Lock()

    state, exists := lt.locks[resource]
    if !exists {
        state = &LockState{}
        lt.locks[resource] = state
    }

    // Case 1: Lock is free -> immediate lock
    if state.owner == "" {
        state.owner = client
        lt.mu.Unlock()
        ch := make(chan bool, 1)
        ch <- true
        return ch
    }

    // Case 2: Client already owns the lock -> idempotent
    if state.owner == client {
        lt.mu.Unlock()
        ch := make(chan bool, 1)
        ch <- true
        return ch
    }

    // Case 3: Lock is held by someone else -> queue waiter
    ch := make(chan bool, 1)
    state.waiting = append(state.waiting, LockWaiter{
        client: client,
        ch:     ch,
    })

    lt.mu.Unlock()
    return ch
}

// Unlock releases the lock and wakes up next waiter (if any)
func (lt *LockTable) Unlock(resource string, client string) {
    lt.mu.Lock()

    state, exists := lt.locks[resource]
    if !exists {
        lt.mu.Unlock()
        return
    }

    if state.owner != client {
        lt.mu.Unlock()
        return
    }

    // If someone is waiting -> give lock to next waiter
    if len(state.waiting) > 0 {
        next := state.waiting[0]
        state.waiting = state.waiting[1:]
        state.owner = next.client
        next.ch <- true
        lt.mu.Unlock()
        return
    }

    // Otherwise -> unlock
    state.owner = ""
    lt.mu.Unlock()
}

func (lt *LockTable) GetState(resource string) *LockState {
    lt.mu.Lock()
    defer lt.mu.Unlock()

    state, exists := lt.locks[resource]
    if !exists {
        state = &LockState{}
        lt.locks[resource] = state
    }
    return state
}

func (lt *LockTable) IsOwner(resource string, client string) bool {
    lt.mu.Lock()
    defer lt.mu.Unlock()

    state, exists := lt.locks[resource]
    if !exists {
        return false
    }
    return state.owner == client
}

