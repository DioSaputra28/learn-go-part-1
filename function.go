package main

import "fmt"

func sayHello(firstName string, lastName string) string {
	return "Hello " + firstName + " " + lastName
}
// Return multiple value
func getFullName() (string, string) {
	return "Dio", "Saputra"
}

func getFullName2() (firstName, lastName string) {
	firstName = "Dio"
	lastName = "Saputra"
	return firstName, lastName
}	

func main() {
	fmt.Println(sayHello("Dio", "Saputra"))
	// Multiple return value wajib ditampung semua return nya
	firstName, lastName := getFullName()
	fmt.Println(firstName, lastName)
	// Jika ingin menampung salah satu return value saja, bisa menggunakan underscore _
	firstName2, _ := getFullName()
	fmt.Println(firstName2)
}