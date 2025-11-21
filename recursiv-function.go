package main

import "fmt"

// Di go kita bisa memanggil function di dalam function itu sendiri
func factionalRecursive(value int) int {
	if value == 1 {
		return 1
	} else {
		fmt.Println("Value :", value)
		return value * factionalRecursive(value-1)
	}
}
func main() {
	result := factionalRecursive(5)
	fmt.Println(result)
}