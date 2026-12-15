package main

import (
	"fmt"
	"log"
	"sync"
)

/*
 * CHANNELS IN GO
 * - Used by goroutines to communicate with each other
 * Channels are typed
 * Channels can be biderectional or unidirectional
 * Channel reading/writing is a blocking I/O call
 * Channels can be bufferred and unbufferred
 *
 */
func main() {

	// Channel created using make()
	//
	integerChannel := make(chan int) // bidirectinal channel  // unbuffered channel

	// Unidirectional channels , created using < - (arrow dash operator)

	// Creating read-only channel
	readOnlyChannel := make(<-chan int)
	log.Print(readOnlyChannel)

	// Creating write-only channel
	writeOnlyChannel := make(chan<- int)
	log.Print(writeOnlyChannel)

	// Conversion between bi-dierctional to unidirectional channel is **implicit**
	biDirectionalChan := make(chan int)
	readOnlyFunc(biDirectionalChan)

	//**** Reading & Writing to channels
	// Reading and Writing to channels is an I/O Blocking call

	go func() {
		integerChannel <- 10 // writing to channel (blocking call)

	}()

	//fmt.Println(<-integerChannel) // reading from a channel (blocking call)

	////// CLOSING channels using the global close() function
	// reading from a closed channel is not an error, it returns zero value of the type of channel, and false as the ok value

	readValue, ok := <-integerChannel
	fmt.Println(readValue)
	fmt.Println(ok)

	close(integerChannel) // close channel

	readValue, ok = <-integerChannel
	fmt.Println(readValue) // returns zero value of the type
	fmt.Println(ok)

	/////// Buffered Channels

	bufferedChan := make(chan string, 2)

	bufferedChan <- "Saish"
	bufferedChan <- "Pawar"
	//bufferedChan <- "Test" /// overflow (writing to a full channel)

	//// Nil channel
	// Closing a nil channel causes a panic

	var nilChannel chan string
	fmt.Println(nilChannel)
	//close(nilChannel) // causes panic

	////// For range over channels --> returns a single value

	var wg = &sync.WaitGroup{}
	for i := range 3 {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			fmt.Println("Starting go routine and listening to channel..")
			<-biDirectionalChan
			fmt.Println("Close() called, closing channel and exiting goroutine..")
		}(i)
	}

	close(biDirectionalChan)

	wg.Wait()
}

func readOnlyFunc(c <-chan int) {

}
