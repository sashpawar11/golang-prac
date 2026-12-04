// INTERFACES
//
// Implementing interfaces in Go is implicit ( there is no 'implements' keyword or explicit way to say that a type implements an interface, if it mattches the methods of interface that means it meets the interface)
package main

import "fmt"

type Shape interface {
	CalcArea() float64
}

type Rectangle struct {
	Length  int
	Breadth int
}

func (r Rectangle) CalcArea() float64 {
	return float64(r.Length) * float64(r.Breadth)
}

func main() {

	myShape := Rectangle{
		Length:  20,
		Breadth: 10,
	}

	fmt.Println(myShape.CalcArea())

}
