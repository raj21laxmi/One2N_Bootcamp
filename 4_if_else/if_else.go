package main

import "fmt"

func main() {
	// 	age := 18

	// 	if age >= 18 {
	// 		fmt.Println("You are an adult.")
	// 	} else {
	// 		fmt.Println("You are not adult.")
	// 	}
	// }

	// age := 16

	// if age >= 18 {
	// 	fmt.Println("You are an adult.")
	// } else if age >= 13 {
	// 	fmt.Println("You are a teenager.")
	// } else {
	// 	fmt.Println("You are not adult.")
	// }

	// var role = "admin"

	// var hasPermission = false

	// if role == "admin" && hasPermission {
	// 	fmt.Println("yes")
	// }

	if age := 25; age >= 18 {
		fmt.Println("Person is an adult", age)
	} else if age >= 13 {
		fmt.Println("Person is a teenager", age)
	}

}
