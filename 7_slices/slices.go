package main

import (
	"fmt"
)

// slice --> dyanamic
// most used contruct in go
// + useful methods

func main() {
	// uninitialized slice is nil
	// var nums []int

	// fmt.Println(nums == nil)
	// fmt.Println(len(nums)) // 0

	// var nums = make([]int, 2, 5)
	// capacity -> maximum number of elements a slice can hold before it needs to be resized
	// fmt.Println(cap(nums)) // 3
	// fmt.Println(nums)      // [0 0 0]

	// nums = append(nums, 1)
	// nums = append(nums, 4)
	// nums = append(nums, 5)
	// nums = append(nums, 6)
	// fmt.Println(nums)      // [0 0 0 1]
	// fmt.Println(cap(nums)) // 6
	// fmt.Println(len(nums)) // 4

	// num := []int{}

	// num = append(num, 1)

	// fmt.Println(num)      // [1]
	// fmt.Println(cap(num)) // 1
	// fmt.Println(len(num)) // 1

	// nums[0] = 3
	// nums[1] = 4
	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)
	// var nums2 = make([]int, len(nums))

	// // copy function

	// copy(nums2, nums)

	// fmt.Println(nums, nums2)

	//  slice operator
	// var nums = []int{1, 2, 3}

	// fmt.Println(nums[0:2])

	//  slices package
	// var nums1 = []int{1, 2}
	// var nums2 = []int{1, 2, 2}

	// fmt.Println(slices.Equal(nums1, nums2))

	// ----- multi dimensional slices
	var nums = [][]int{{1, 2}, {3, 4}}

	fmt.Println(nums) // [[1 2] [3 4]]

}
