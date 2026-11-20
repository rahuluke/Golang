package main

import (
	"fmt"
	"time"
)

// func task(id int) {
// 	fmt.Println("doing task", id)
// }

// func main() {
// 	for i := 0; i <= 10; i++ {
// 		go task(i)
// 	}
// }

func task(id int) {
	fmt.Println("doing task", id)
}

func main() {
	for i := 0; i <= 10; i++ {
		go task(i)
	}

	time.Sleep(time.Second * 2)
}

// -3 GPT
// func printMessage() {
// 	fmt.Println("Hello from goroutine")
// }

// func main() {
// 	go printMessage()

// 	fmt.Println("hello from main")

// 	time.Sleep(time.Second * 2)
// }
