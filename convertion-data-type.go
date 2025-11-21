package main

import "fmt"

func main() {
	var nilai32 int32 = 100000
	var nilai64 int64 = int64(nilai32)
	var nilai8 int16 = int16(nilai32)

	fmt.Println("Ini nilai int32 =", nilai32)
	fmt.Println("Ini nilai int64 dari int32 =", nilai64)
	fmt.Println("Ini nilai int16 dari int32 =", nilai8)

	var name string = "Dio Saputra"
	var e byte = name[0]
	var eString string = string(e)

	fmt.Println("Ini adalah string =", name)
	fmt.Println("Ini adalah byte dari string =", e)
	fmt.Println("Ini adalah string dari byte =", eString)
}