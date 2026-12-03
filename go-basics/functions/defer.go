package main

import "fmt"

func main() {

	//defer - invokes a function whose exeuction is deferred\
	////// multiple deferred functions execute in LIFO order (Last in first out)
	///// Used for cleanups and panics

	// simple example
	msg := "Hello, "
	greeting := func(name string) {
		fmt.Println(msg, name)
	}

	defer greeting("Saish") //deferred exec (executed last)
	defer greeting("Pawar") //deferred exec (executed second)

	//defered anonymous function
	defer func(name string) {
		fmt.Println("Deferred function\n ", msg, name)
	}("Alice") //deferred exec (executed first)  // LIFO order

	greeting("Sash")
	msg = "Hey there," // control goes to end of function
}
