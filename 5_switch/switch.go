package main

import (
	"fmt"
)

func main() {

	//i := 5

	// switch i {
	// case 1:
	// 	println("one")
	// case 2:
	// 	println("two")
	// case 3:
	// 	println("three")
	// default:
	// 	println("other")
	// }

	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("It's the weekend!")
	// default:
	// 	fmt.Println("It's a workday.")
	// }

	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Printf("its an integer")
		case string:
			fmt.Printf("its a string")
		case bool:
			fmt.Printf("its a boolean")
		default:
			fmt.Printf("other %v", t)

		}
	}

	whoAmI("tanuja")

}
