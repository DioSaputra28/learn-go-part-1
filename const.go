package main

import "fmt"

func main() {
	// Const adalah variable yang tidak bisa di ubah lagi setelah di deklarasi
	const hello = "Hello, World!"
	fmt.Println(hello)

	const (
		firstName = "Dio"
		lastName  = "Saputra"
	)
	// fmt.Println("Nama lengkap saya adalah ", firstName, lastName)
}
