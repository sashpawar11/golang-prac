package main

import "fmt"

// Embedding
//

type Engine struct {
	Horsepower int
}

type Car struct {
	Model  string
	Engine // embedded type
}

func main() {

	c := Car{
		Model:  "Hyundai",
		Engine: Engine{Horsepower: 800},
	}

	// c.Horsepower is coming from embedded types field which is promoted to Car
	fmt.Println(c.Model, c.Horsepower) // Embedding / promotion in action
}
