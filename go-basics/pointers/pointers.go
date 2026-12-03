package main

import "fmt"

type employee struct {
	firstName string
	lastName  string
}

func main() {
	//////////////// POINTERS
	// Memory divided into 2 parts:
	// Stack - stores function calls , execution
	// Heap - stores dynamic variables, storage

	// *** POINTERS - holds memory address of a variable
	// Size of pointers remain constant across all data types
	// Zero value for pointer variable - nil
	// Limitaiton - not alloved for constants, primitive literals

	// * prefix (indirection operator) for a variable signifies it is a pointer variable - stores address to that variable
	// // * also used to dereference a pointer variable(retievies value stored at the address pointed by the pointer)
	// & used as prefix, to get the address value of the pointer variable

	// Pointer variables
	var a *int
	var b *bool
	var c *string
	//var nilPtr *int

	x := 20
	y := true
	z := "saish"

	// addersses of variablesassigned to pointers
	a = &x
	b = &y
	c = &z

	fmt.Println(a, b, c)

	// dereferences to get value pointed at the address
	fmt.Println(*a, *b, *c)

	//fmt.Println(*nilPtr) // causes panic

	//	myMap := map[int]string{
	//		1: "a",
	//		2: "b",
	//	}
	//
	// var mapptr *int
	// mapptr = &myMap
	// fmt.Println(&myMap)

	number := 20
	increment(&number) // passing memory (pointer) of the variable
	fmt.Println("Increment number ptr: ", number)

	org := employee{
		"Saish",
		"Pawar",
	}
	fmt.Println(org)

	updateStruct(&org, "Sash", "")
	fmt.Println(org)

}

func increment(i *int) { // modifying value pointed at the memory address
	*i++ // mutability
}

// passing pointer to the struct param instead of a copy of it (normal param)
func updateStruct(s *employee, firstName string, lastName string) {
	switch {
	case firstName != "":
		s.firstName = firstName
	case lastName != "":
		s.lastName = lastName
	}
}
