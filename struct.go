package main

import "fmt"

type Costumer struct {
	Name, Address string //Ini adalah field
	Age           int
	// nyoba         func(string) string
}

// Ini adalah cara menambahkan method pada struct
func (costumer Costumer) sayHello(name string) string {
	return "Hello " + name + ", My Name is " + costumer.Name
}

func main() {
	var dio Costumer
	dio.Name = "Dio Saputra"
	dio.Address = "Indonesia"
	dio.Age = 22

	fmt.Println(dio)

	shofia := Costumer{
		Name: "Shofia",
		Age: 18,
		Address: "Indonesia",
	}
	fmt.Println(shofia)
	fmt.Println(dio.sayHello("Budi"))
	fmt.Println(shofia.sayHello("Andi"))
}
