package main

import "fmt"

func main() {
	bulan := [...]string{
		"Januari",
		"Februari",
		"Maret",
		"April",
		"Mei",
		"Juni",
		"Juli",
		"Agustus",
		"September",
		"Oktober",
		"November",
		"Desember",
	}

	slice := bulan[4:7]
	fmt.Println(slice)
	fmt.Println(cap(slice))
	slice[0] = "Mei Baru"
	slice[1] = "Juni Baru"
	slice[2] = "Juli Baru"
	fmt.Println(bulan)
	slice = append(slice, "Bulan-Baru", "Bulan-Baru-Lagi", "Bulan-Terakhir", "Bulan-Overcap", "Bulan-Final", "Bulan-Extra")
	fmt.Println(slice)
	fmt.Println(bulan)
	fmt.Println(cap(slice))
} 