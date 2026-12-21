package main

import (
	"fmt"
	"sync"
	"time"
)

//////// MUTEX -> Stands for mutual exclusion
////// RWMutex is a more flexible, performant mutex in Go
///// Mutexes used in critcal part of the code
// Mutexes help access a shared resource in memory in a synchronized manner
// Write Locks are blocking
// Read Locks are non-blocking
// It provides RWMutex.Lock()  & RWMutex.Unlock() methods

/// RWMutexes usuall used in Read Heavy workloads  - not optimal for write heavy (use simpler sync.Mutex)

// Recommended to write unlocs in defer method to ensure all locks are cleanly unlocked incase of failures or errors
type Vehicle struct {
	mu    sync.RWMutex
	price int
}

func (v *Vehicle) UpdatePrice(amount int) {
	v.mu.Lock() /// blocking lock
	//	defer v.mu.Unlock()
	v.price += amount
}

func (v *Vehicle) GetPrice() int {
	v.mu.RLock() //// Read Lock - non blocking
	//	defer v.mu.RUnlock()
	return v.price
}

func main() {

	var wg sync.WaitGroup

	ferrari := &Vehicle{price: 20000}

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(1 * time.Second)
			ferrari.UpdatePrice(i)
		}()
	}

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			time.Sleep(1 * time.Second)

			fmt.Printf("Vehicle Price Realtime: %d\n", ferrari.GetPrice())
		}()
	}

	wg.Wait()
}
