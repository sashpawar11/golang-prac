package conceptsprac

import "fmt"

func main() {
	x := Car{
		"s",
		2,
		1,
	}
	bike := Bike{
		"yamaha",
		500,
		1,
		"red",
	}

	OperateVehicle(&x)
	OperateVehicle(&bike)

	fmt.Println("Car State: ", x.state)
	fmt.Println("Bike State: ", bike.state)

}

type Vehicle interface {
	StartIgnition()
	StopIgnition()
}

type Car struct {
	model      string
	horespower int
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

func OperateVehicle(object Vehicle) {
	fmt.Printf("Processing Object : %+v\n", object)
	object.StopIgnition()
	fmt.Println("Vehichle Stopped")
}
