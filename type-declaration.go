package main

import "fmt"

func main() {
	// Type Declaration
	type NoKTP string

	// Kita bisa membuat alias dari tipe data yang sudah ada
	var ktpDio NoKTP = "317xxxxxxxxxxxx"
	fmt.Println("No KTP Dio =", ktpDio)

	var ktp string = "2222222222"
	var ktpBaru NoKTP = NoKTP(ktp)
	fmt.Println("No KTP Baru =", ktpBaru)
}