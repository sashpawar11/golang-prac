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

// Derived Types
type Human struct {
	gender string
}

func (h Human) GetGender() string {
	return h.gender
}

// derived from user-defined type Human
// This is not inheritance - they are different types and dont share methods(only fields are shared) - go does not support inheritance
// Go supports composition and promotion instead
type Student Human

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

	s := Student{gender: "male"}
	fmt.Println(s.gender) // go promotes fields
	/// s.GetGender() inaccessible

}
