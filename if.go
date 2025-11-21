package main

import "fmt"

func main() {
	name := "Dio Saputra"

	if name != "Dio Saputra" {
		fmt.Println("Hello Dio, welcome back!")
	} else {
		fmt.Println("Hello, guest!")
	}

	// if short statement
	if length := len(name); length > 5 {
		fmt.Println("Nama terlalu panjang")
	} else {
		fmt.Println("Nama sudah benar")
	}
}
