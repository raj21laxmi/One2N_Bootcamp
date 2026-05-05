package main

import "fmt"

func isEven(num int) bool {
	return num%2 == 0
}

func isOdd(num int) bool {
	return num%2 != 0
}

func isPrime(num int) bool {
	if num <= 1 {
		return false
	}
	for i := 2; i*i <= num; i++ {
		if num%i == 0 {
			return false
		}
	}
	return true
}

func isOddPrime(num int) bool {
	return isOdd(num) && isPrime(num)
}

func evenAndMultipleOf5(num int) bool {
	return num%2 == 0 && num%5 == 0
}

func oddMultipleOf3GreaterThan10(num int) bool {
	return num%2 != 0 && num%3 == 0 && num > 10
}

type condition func(int) bool

func filter(nums []int, cond condition) []int {
	var result []int

	for _, n := range nums {
		if cond(n) {
			result = append(result, n)
		}
	}

	return result
}

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}

	fmt.Println("Even:", filter(numbers, isEven))
	fmt.Println("Odd:", filter(numbers, isOdd))
	fmt.Println("Prime:", filter(numbers, isPrime))
	fmt.Println("Odd Prime:", filter(numbers, isOddPrime))
	fmt.Println("Even & Multiple of 5:", filter(numbers, evenAndMultipleOf5))
	fmt.Println("Odd & Multiple of 3 > 10:", filter(numbers, oddMultipleOf3GreaterThan10))
}
