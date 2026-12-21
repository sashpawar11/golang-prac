/// WORKER Pattern - Go

package main

import (
	"fmt"
	"time"
)

func worker(workerID int, jobs <-chan int, results chan<- int) {

	for j := range jobs {
		fmt.Printf("Starting job %d , with worker %d\n", j, workerID)
		time.Sleep(1 * time.Second)
		fmt.Printf("Completed job %d , with worker %d\n", j, workerID)
		results <- j * 5 // SIMULATE writing value to channel
	}

}

func main() {

	const numOfJobs = 5
	jobs := make(chan int, numOfJobs)    // bufferred chanel of size 5 ( queue)  // basically this would be our job queue which workers listen to
	results := make(chan int, numOfJobs) // buffferred channel of size 5 (quuee)

	for w := 1; w <= 3; w++ {
		/// this will initialize 3 worker goroutines, which will be blocked/waiting to receive job from the  jobs channel ( for range jobs loop)
		go worker(w, jobs, results)
	}

	for j := 1; j <= numOfJobs; j++ {
		jobs <- j /// write job to job queue (channel)
	}

	close(jobs)

	for a := 1; a <= numOfJobs; a++ {
		<-results
	}
}
