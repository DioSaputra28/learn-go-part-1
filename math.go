package main

import "fmt"

func main() {
	// Pertambahan
	var a = 10
	var b = 20
	var hasilTambah = a + b
	fmt.Println("Hasil Pertambahan =", hasilTambah)

	// Pengurangan
	var hasilKurang = b - a
	fmt.Println("Hasil Pengurangan =", hasilKurang)

	// Perkalian
	var hasilKali = a * b
	fmt.Println("Hasil Perkalian =", hasilKali)

	// Pembagian
	var hasilBagi = b / a
	fmt.Println("Hasil Pembagian =", hasilBagi)

	// Modulus
	var hasilModulus = b % a
	fmt.Println("Hasil Modulus =", hasilModulus)

	// Augmented Assignment
	var c = 10
	c += 5
	fmt.Println("Hasil Augmented Assignment (c += 5) =", c)
}