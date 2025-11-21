package main

import "fmt"

func main() {

	counter := 1

	for counter <= 10 {
		fmt.Println("Perulangan ke", counter)
		counter++
	}

	for i := 1; i <= 10; i++ {
		fmt.Println("Perulangan ke i", i)
	}

	names := [...]string{
		"Joko",
		"Dio",
		"Yoyo",
		"Yono",
		"Rio",
		"Qoyo",
		"Mayo",
		"Rino",
	}
	fmt.Println(len(names))

	// Manual
	for i := 1; i < len(names); i++ {
		fmt.Println("Index Manual", i,"=", names[i])
	}

	// Range
	for index, value := range names {
		fmt.Println("Index", index, "=", value)
	}

	// Jika tidak ingin menggunakan index
	for _, value := range names {
		fmt.Println("Value saja =", value)
	}
}