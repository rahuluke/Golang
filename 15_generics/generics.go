package main

import "fmt"

func printSlice[T int | string | bool](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// func printStringSlice(items []string) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

func main() {
	// nums := []int{1, 2, 3}
	names := []string{"golang", "typescript"}
	// vals :=
	printSlice(names)
}
