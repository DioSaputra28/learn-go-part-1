package main

import "fmt"

func endApp() {
	fmt.Println("Aplikasi selesai")
}

// panic digunakan untuk menghentikan program secara tiba-tiba
func runApp(error bool) {
	defer endApp()
	if error {
		panic("Aplikasi mengalami error")
	}
	fmt.Println("Aplikasi berjalan")
}

func main() {
	runApp(true)
}	