package main

import "fmt"

func variadicFunction(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	result := variadicFunction(1, 2, 3, 4, 5)
	fmt.Println("Total:", result)
	// Jika kita sudah memiliki slice
	nums := []int{6, 7, 8, 9, 10}
	result2 := variadicFunction(nums...)
	fmt.Println("Total dari slice:", result2)
}