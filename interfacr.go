package main

import "fmt"

// Interface adalah sebuah kontrak yang berisi definisi method-method
type HasName interface {
	GetName() string
}

// Struct yang di anggap mengimplementasi interface adalah struct yang memiliki method sesuai dengan method yang didefinisikan di interface
type Person struct {
	Name string
}

// Ini adalah contoh cara implementasi interface pada struct, go akan otomatis menganggap struct Person mengimplementasi interface HasName karena memiliki method GetName
func (person Person) GetName() string {
	return person.Name
}

// Interface juga bisa digunakan sebagai parameter function
// Jika kita menggunakan interface sebagai parameter function, maka function tersebut hanya bisa menerima object/struct yang mengimplementasi interface tersebut
// Dan juga kita bisa memanggil method-method yang ada di interface tersebut
// Jika kita memanggil method yang ada di interface pada function ini, maka yang akan di eksekusi adalah method yang ada di struct yang nama methodnya sama dengan method yang ada di interface
func sayHelloWithInterface(hasName HasName) {
	fmt.Println("Hello ", hasName.GetName())
}

type Sound interface {
	Speak() string
}

type Dog struct {}

func (dog Dog) Speak() string {
	return "Woof!"
}

type Cat struct{}

func (cat Cat) Speak() string {
	return "Meow!"
}

func makeSound(animal Sound) {
	fmt.Println(animal.Speak())
}

func main() {
	sayHelloWithInterface(Person{Name: "Dio"})
	makeSound(Dog{})
	makeSound(Cat{})
}