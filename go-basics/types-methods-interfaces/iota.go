package main

import "fmt"

// Go Does not support Enums
// Instead it has iota
type Size int

const (
	Small  Size = iota // auto assigns 0
	Medium             // 1
	Large              // 2
)

const (
	Low  Size = iota * 2 // auto assigns 0
	Med                  // 2
	High                 // 4
)

func main() {
	fmt.Println(Small, Medium, Large)
	fmt.Println(Low, Med, High)

}
