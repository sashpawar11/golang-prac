package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

////// Context allows to signal that an operation can be cancelled.
// A deadline can be defied with a context, specifying the maximum type for a operation to complete
// Deadline types -> WithTimeout, WithDeadline, WithCancel
// Can be used to carry arbitrary values
/// Context should be passed as first argument of a func
// Common usecases is in HTTP servers
// Cancellation signals, cause etc.
// Not ideal to be used as optional parametes fo functions

func SimulateLongTask(ctx context.Context) {

	// The for-select loop is a standard Go pattern for background workers.
	// for {} is basically while loop
	/*  select looks like a switch statement, but it works exclusively with channels:
		-------It checks all its case channel operations to see which ones are ready to send or receive.
		------If no channel is ready, it normally pauses (blocks) until one is.
		------Because this code includes a default case, it never pauses—if <-ctx.Done() isn't ready, it immediately runs the default block instead.
	    ------ In GO, all select cases executes simaltenausly, depending on whichever case is ready first.

	*/

	// infinite loop
	for {
		select {
		case <-ctx.Done(): // <-- used to recive value from channel, ctx.Done creates a channel that listens to parent context (usually withCancel, withTimeout)
			fmt.Println("Context cancellled, task exiting..")
			return
		default:
			fmt.Println("Simulating operation...")
			time.Sleep(1 * time.Second)
		}
	}
}

func main() {

	//ctx := context.Background() //Create parent context, and it is immutable

	// Create context with 5 sec timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// Creating derived contexts
	ctx = context.WithValue(ctx, "userID", 20)
	log.Print(ctx.Value("userID"), &ctx)

	defer cancel() // ensure cancellation happens when main exits // prevent memory leaks

	go SimulateLongTask(ctx)

	time.Sleep(2 * time.Second) // simulate main therad work

	fmt.Println("Cancelling context..")
	cancel() // call cancel on context

	time.Sleep(1 * time.Second) // wait for goroutine to finish

}
