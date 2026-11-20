package main

// func main() {
// 	chan1 := make(chan int)
// 	chan2 := make(chan string)

// 	go func() {
// 		cha1 <- 10
// 	}()

// 	go func() {
// 		chan2 <- "pone"
// 	}()

// 	for i := 0; i < 2; i++ {
// 		select {
// 		case chan1Val := <-chan1:
// 			fmt.Println("Received data from chan1", chan1Val)
// 		case chan2Val := <-chan2:
// 			fmt.Println("received data from chan2", chan2Val)
// 		}
// 	}
// }

// func emailSender(emailChan chan string, done chan bool) {
// 	defer func() {
// 		done <- true
// 	}()

// 	for email := range emailChan {
// 		fmt.Println("sending email to", email)
// 	}
// }

// func main() {
// 	emailChan := make(chan string, 100)
// 	done := make(chan bool)

// 	for i := 0; i < 100; i++Println()
// 		emailChan <- fmt.Sprintf("%d@gmail.com", i)
// 	}

// emailChan <- "1@example.com"
// emailChan <- "2@example.com"

// fmt.Println(<-emailChan)
// fmt.Println(<-emailChan)

// 	<-done
// }

// // goroutine synchronizer
// func task(done chan bool) {

// 	defer func() {
// 		done <- true
// 	}()
// 	fmt.Println("Processing...")
// }

// func main() {
// 	done := make(chan bool)

// 	go task(done)

// 	<-done
// }

// 2
// func processNum(numChan chan int) {
// 	fmt.Println("processing number", <-numChan)
// }

// func main() {

// 	numChan := make(chan int)

// 	go processNum(numChan)

// 	numChan <- 5

// 1 	//Create a channel
// 	messagechan := make(chan string)
// 	// send data into channel \\ channel are blocking
// 	messagechan <- "these is channel deta"
// 	//received channel
// 	msg := <-messagechan
// 	fmt.Println(msg)
// }
