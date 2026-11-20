package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://example.com"

func main() {
	fmt.Println("LCO web Request")

	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	fmt.Printf("Response is of type: %T\n", response)

	defer response.Body.Close() //caller's responsibility to close the connections

	databyte, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	constant := string(databyte)

	fmt.Println(constant)

}
