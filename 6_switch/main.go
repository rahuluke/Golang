package main

import (
	"fmt"
)

func main() {

	// multiple condition switch
	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("it's weekend")
	// default:
	// 	fmt.Println("it is workday")
	// }

	// type switch
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("its an integer")

		case string:
			fmt.Println("its a String")

		case bool:
			fmt.Println("its a boolean")

		default:
			fmt.Println("other", t)

		}
	}

	whoAmI("%")

}
