package main

import "fmt"

func main() {
	var name string
	name = "Dio Saputra"
	fmt.Println("Nama saya adalah ", name)

	var age = 18
	fmt.Println("Umur saya adalah ", age)


	// Membuat variable tanpa var
	country := "Indonesia"
	fmt.Println("Saya berasal dari ", country)

	// Multiple variable
	var (
		firstName = "Dio"
		lastName  = "Saputra"
	)

	var (
		height int
	)
	height = 170
	fmt.Println("Nama lengkap saya adalah ", firstName, lastName)
	fmt.Println("Tinggi saya adalah ", height, "cm")
}