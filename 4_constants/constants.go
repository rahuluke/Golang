package main

import (
	"fmt"
)

// we can declare variable out side of func only expect these (:=)
// name := "golang"
// const name = "pintu"
const age = 33

func main() {
	// :=
	// const name = "golang"
	// const age = 30
	// fmt.Println(age)

	// we can give multipal constant
	const (
		port = 5000
		host = "localhost"
	)

	// port = 5500

	fmt.Println(port, host)

}
