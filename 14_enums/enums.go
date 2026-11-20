package main

import "fmt"

// 1----- type OrderStatus int
// // integer automatic count
// const (
// 	Received OrderStatus = iota
// 	Confirmed
// 	Prepared
// 	Delivered
// )

// 2------ type OrderStatus string
// // for string
// const (
// 	Received  OrderStatus = "received"
// 	Confirmed             = "confirmed"
// 	Delivered             = "prepared"
// 	Prepared              = "deliverd"
// )

func changeOrderStatus(status OrderStatus) {
	fmt.Println("Changing order status to", status)
}

func main() {
	changeOrderStatus(Confirmed)
}
