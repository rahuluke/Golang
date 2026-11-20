package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("welcome to files in golang")
	content := "This need to go in a file - LearnCodeOnline.in"

	file, err := os.Create("./myNewfile.txt")

	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}

	fmt.Println("Length is: ", length)
	defer file.Close() // addding defer cause if we add new func in above it will close file at last

	readFile("./myNewfile.txt")
}

func readFile(filname string) {
	databyte, err := os.ReadFile(filname)
	// if err != nil {
	// 	panic(err)
	// }
	checkNilErr(err)

	fmt.Println("Text data inside the file is \n", string(databyte))
}

func checkNilErr(err error) {
	if err != nil {
		panic(err)
	}
}
