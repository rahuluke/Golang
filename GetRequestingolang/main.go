package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	fmt.Println("hello from Learncodesline.in")
	// PerformanceRequest()
	// PerformPostJsonRequest()

}

func PerformanceRequest() {
	const url = "http://localhost:8000/get"

	response, err := http.Get(url)
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	fmt.Println("Status code:", response.StatusCode)
	fmt.Println("Content length:", response.ContentLength)

	var responseString strings.Builder

	content, err := io.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}

	byteCount, err := responseString.Write(content)
	if err != nil {
		panic(err)
	}

	fmt.Println("ByteCount:", byteCount)
	fmt.Println(responseString.String())

	// fmt.Println((content))
	// fmt.Println(string(content))
}

func PerformPostJsonRequest() {
	const myurl = "http://localhost:8000/post"

	//fake json payload

	requestBody := strings.NewReader(`
		{
			"coursename":"Let's go with golang",
			"price":0,
			"platform":"learnCodeOnline.in"
		}
	`)
	response, err := http.Post(myurl, "application/json", requestBody)

	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	content, _ := io.ReadAll(response.Body)

	fmt.Println(string(content))

}

func PerformPostFormRequest() {
	const myurl = "http://localhost:8000/postform"

	//formdata

	data := url.Values{}
	data.Add("firstname", "hites")
	data.Add("lastname", "pappu")
	data.Add("email", "hites@123")

	response, err := http.PostForm(myurl, data)
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	content, _ := io.ReadAll(response.Body)
	fmt.Println(string(content))

}
