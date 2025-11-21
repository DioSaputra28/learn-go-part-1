package main

import "fmt"

func main() {
	var names [3]string

	names[0] = "Dio"
	names[1] = "Saputra"
	names[2] = "Pratama"

	fmt.Println("Names =", names)
	fmt.Println("Index ke 0 = ", names[0])
	fmt.Println("Index ke 1 = ", names[1])
	fmt.Println("Index ke 2 = ", names[2])
	fmt.Println("Jumlah element =", len(names))

	var values = [...]int {
		10,
		20,
		30,
		40,
		50,
	}
	fmt.Println("Values =", values)

	// Operasi array
	// Mengubah nilai array
	values[0] = 100
	fmt.Println("Values =", values)

	// Melihat panjang array
	fmt.Println("Panjang array values =", len(values))
}