package main

import (
	"fmt"
	"time"
)

// // SELECT used to compose channels, read values etc
// / All the cases from select execute simultaneously, whichever one is ready fist
// Channel reading/writing is a blocking call so it can deadlock if no channel is ready, hence use a timeout or cancel signals to prevent goroutine leaks
// / As soon as a channel is ready / value received, the select is unblocked
func main() {

	chan1 := make(chan int)
	chan2 := make(chan int)

	go func() {
		for i := range 3 {
			chan1 <- i
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		for i := range 3 {
			chan2 <- i
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		for {
			select {
			case value := <-chan1:
				fmt.Println("Reading value from chan1:", value)
			case value := <-chan2:
				fmt.Println("Reading value from chan2:", value)
				// case <-time.After(2 * time.Second): // 2nd way of exiting
				// 	fmt.Println("Timeout!")
				// 	return
			}
		}
	}()

	// simulating for select exit using chan close signal
	time.Sleep(2 * time.Second)
	close(chan1)
	fmt.Print("close chan1 signalled")
	close(chan2)
	fmt.Print("close chan2 signalled")

}
