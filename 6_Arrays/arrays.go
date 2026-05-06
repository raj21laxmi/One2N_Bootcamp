package main

import "fmt"

func main() {
	// var nums [4]int

	// nums[0] = 1

	// fmt.Println(nums) // [1 0 0 0]

	// fmt.Println(nums[0]) // 1

	// fmt.Println(len(nums)) // 4

	// var vals [4]bool
	// vals[2] = false

	// fmt.Println(vals) // [false false true false]

	//   giving values at the time of declaration
	// nums := [3]int{1, 2, 3}
	// fmt.Println(nums) // [1 2 3]

	// 2d arrays

	nums := [2][2]int{{3, 4}, {5, 6}}

	fmt.Println(nums) // [[3 4] [5 6]]
}

//  - Fixed size, that is predictable
// - Memory Optimized, as all elements are stored contiguously in memory
// - Contant time access
