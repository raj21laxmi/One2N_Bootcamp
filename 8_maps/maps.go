package main

import (
	"fmt"
	"maps"
)

func main() {

	// creating map
	//m := make(map[string]string)

	// // setting an element
	// m["name"] = "golang"
	// m["area"] = "backend"

	// // getting an element
	// fmt.Println(m["name"], m["area"]) // golang backend
	// fmt.Println(len(m))               // 2
	// // imp : if key does not exits in the map then it returns zero value
	// fmt.Println(m["phone"])

	// n := make(map[string]int)
	// n["age"] = 30
	// // fmt.Println(n["age"])   // 30
	// // fmt.Println(n["phone"]) // 0

	// // deleting an element
	// fmt.Println(m) // map[area:backend name:golang]
	// delete(m, "area")
	// fmt.Println(m) // map[name:golang]

	// clear(n)
	// fmt.Println(n) // map[]

	// m1 := map[string]int{"price": 100, "quantity": 2}
	// fmt.Println(m1)

	// k, ok := m1["price"]

	// fmt.Println(k, ok)

	// if ok {
	// 	fmt.Println("all ok")
	// } else {
	// 	fmt.Println("not ok")
	// }
	m1 := map[string]int{"price": 40, "phones": 2}
	m2 := map[string]int{"price": 40, "phones": 9}

	fmt.Println(maps.Equal(m1, m2))

}
