package main

import "fmt"

func logging() {
	fmt.Println("Berhasil menjalankan function")
}

// Defer berguna untuk memanggil sebuah function jika sebuah function selesai dijalankan, mau itu berhasil ataupun gagal
func runFunction() {
	defer logging()
	fmt.Println("Function Di jalankan")
}

func main() {
	runFunction()
}