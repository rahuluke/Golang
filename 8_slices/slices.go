package main

import "fmt"

// slice -> dynamic
// most used construct in go
// + usefull methods

func main() {
	// uninitialized slice is nil
	// var nums []int
	// fmt.Println(len(nums))
	// fmt.Println(nums == nil)

	// make([]Type, length, capacity)
	// var nums = make([]int, 2, 5)
	// var nums = make([]int, 2, 5)

	// fmt.Println(len(nums))

	// nums = append(nums, 1)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)
	// var nums2 = make([]int, len(nums))
	// // copy function
	// copy(nums2, nums)
	// fmt.Println(nums, nums2)

	// slice operator

	var nums = []int{10, 20, 30}
	fmt.Println(nums[0:3])
	fmt.Println(nums[:2])

}
