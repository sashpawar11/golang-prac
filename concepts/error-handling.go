package conceptsprac

import (
	"errors"
	"fmt"
)

var (
	ERR_INVALID   = errors.New("Invalid var")
	ERR_NOT_FOUND = errors.New("Not Found!")
)

func main2() {

	i := false
	fmt.Println("Hello")
	if err := processErrors(i); err != nil {
		switch err {
		case ERR_INVALID:
			return
		case ERR_NOT_FOUND:
			return
		default:

		}

	}

}

func checkIsTrue(x bool) error {

	if x == true {
		return ERR_INVALID
	}

	return ERR_NOT_FOUND
}

func processErrors(i bool) error {
	if err := checkIsTrue(i); err != nil {
		return fmt.Errorf("Error occurred: %w", err)
	}
	return nil
}
