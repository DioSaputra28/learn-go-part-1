package main

import "fmt"

func finish() {
	fmt.Println("Sistem sudah selesai")
	// Recover digunakan untuk menangkap panic, dan sistem tetap berjalan 
	message := recover()
	if message != nil {
		fmt.Println("Sistem mengalami masalah:", message)
	}
}

func sistem(bug bool) {
	defer finish()
	if bug {
		panic("Sistem mengalami bug")
	}
	fmt.Println("Sistem berjalan dengan baik")
}

func main() {
	sistem(true)
}