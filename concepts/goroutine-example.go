package main

/// Go routines are basically lightweight threads created and managed by the Go runtime
// They are fast, and easy to switch as they don't rely on os-level process as all are running inside a go process and hence the go scheduler can easily manage it
// go routine can be launched by prefixing the 'go' keyword (e..g before function call)
// Similar to js async but function dont explicitly define if they execute async or sync in go
//
// WaitGroup is used so that the program can wait for the completion of the goroutine processes (main thread)
//// WaitGroup is basically a memory safe counter -> uses Add(), Wait() and Done() methods
//// Used to prevent goroutine leaks

import (
	"fmt"
	"log"
	"sync"
	"time"
)

type Vehicle interface {
	StartIgnition()
	StopIgnition()
}

type Car struct {
	model      string
	horsepower int
	state      int
}

func (c *Car) StartIgnition() {
	c.state = 1
}

func (c *Car) StopIgnition() {
	c.state = 0
}

type Bike struct {
	model      string
	horsepower int
	state      int
	color      string
}

func (b *Bike) StartIgnition() {
	b.state = 1
}

func (b *Bike) StopIgnition() {
	b.state = 0
}

func (b *Bike) CrashBike() {
	b.state = 1
}

func OperateVehicle(object Vehicle, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Second) // simulate processinng time
	object.StopIgnition()
	log.Printf("Processed Vehicle %+v\n", object)
	fmt.Println("Vehichle Stopped")
}

func ProcessVehicles(vehicles []Vehicle, wg *sync.WaitGroup) {

	for _, vehicle := range vehicles {
		go OperateVehicle(vehicle, wg)
	}
}
func main() {
	var wg sync.WaitGroup

	vehicleFleet := []Vehicle{
		&Car{model: "bmw", horsepower: 2000, state: 1},
		&Car{model: "ferrari", horsepower: 123, state: 0},
		&Bike{model: "Hyabuza", horsepower: 1200, state: 1},
	}

	wg.Add(3) //waitgroup counter // no of goroutines specified

	ProcessVehicles(vehicleFleet, &wg)

	wg.Wait() // ensures program waits till all goroutines complete
}
