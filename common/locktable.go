package common

import (
    "sync"
)

type LockWaiter struct {
    client string
    ch     chan bool
}

// LockState keeps track of the current owner, a queue of waiters,
// and the stored Value for the resource (used by READ/WRITE).
type LockState struct {
    owner   string
    waiting []LockWaiter
    Value string
}

// LockTable holds locks for multiple resources and needs a mutex
// because the server handles concurrent requests.
type LockTable struct {
    mu    sync.Mutex
    locks map[string]*LockState
}

// Constructor for LockTable
func NewLockTable() *LockTable {
    return &LockTable{
        locks: make(map[string]*LockState),
    }
}

// Lock will either grant the lock immediately or enqueue the caller.
// It returns a channel that will deliver true when the caller holds the lock.
// The caller can either check the channel non-blocking
// or block on it to wait until lock is acquired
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
        ch <- true // indicate immediate success
        return ch
    }

    // Case 2: Client already owns the lock -> idempotent
    // If the client asks to lock again, treat it as success 
    if state.owner == client {
        lt.mu.Unlock()
        ch := make(chan bool, 1)
        ch <- true
        return ch
    }

    // Case 3: Lock is held by someone else -> queue waiter
    // We create a channel for this waiter and append to FIFO queue.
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
        // no such resource, nothing to do
        lt.mu.Unlock()
        return
    }

    if state.owner != client {
        // only the owner can unlock; ignore otherwise
        lt.mu.Unlock()
        return
    }

    // If someone is waiting -> give lock to next waiter
    if len(state.waiting) > 0 {
        next := state.waiting[0]
        state.waiting = state.waiting[1:]
        state.owner = next.client
        // notify the next waiter that they now hold the lock
        next.ch <- true
        lt.mu.Unlock()
        return
    }

    // Otherwise -> unlock
    state.owner = ""
    lt.mu.Unlock()
}

// GetState returns the LockState for a resource, creating it if missing.
// This is used by server to read/write the Value (no copy, so be careful).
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

// IsOwner checks whether the given client currently holds the lock.
func (lt *LockTable) IsOwner(resource string, client string) bool {
    lt.mu.Lock()
    defer lt.mu.Unlock()

    state, exists := lt.locks[resource]
    if !exists {
        return false
    }
    return state.owner == client
}

