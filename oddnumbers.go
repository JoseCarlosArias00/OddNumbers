package main

import (
	"fmt"
)

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println("Odd numbers from 1 to 10:")
	checkEvenOdd(numbers)
}
func checkEvenOdd(numbers []int) {
	for _, n := range numbers {
		if n%2 == 0 {
			fmt.Println(n, "is an even number")
		} else {
			fmt.Println(n, "is an odd number")
		}
	}
	fmt.Println()
}
