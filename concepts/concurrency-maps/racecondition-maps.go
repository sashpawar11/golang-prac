package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	var wg sync.WaitGroup
	maps := make(map[string]int)

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			time.Sleep(1 * time.Second)
			maps[fmt.Sprintf("Key-%d", i)] = i // race condition
		}()
	}

	wg.Wait()
}
