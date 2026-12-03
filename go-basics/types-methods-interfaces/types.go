package main

import "fmt"

type Square struct {
	length int
}

// function method defined for types

// the () before func name is the receiver -> defines method on the type
// value receiver
func (s Square) CalcArea() int {
	return s.length * s.length
}

// pointer receiver
func (s *Square) UpdateLength(l int) {
	s.length = l
}

func main() {

	////// TYPES
	// User-Defined
	type test int
	type person struct{}
	type member string

	mySquare := Square{
		length: 4,
	}

	fmt.Println(mySquare.CalcArea())
	mySquare.UpdateLength(16)
	fmt.Println(mySquare.CalcArea())

}
