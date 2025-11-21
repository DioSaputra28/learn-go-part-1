package main

import "fmt"

func main() {

	// Struktur Data Map = map[keyTipe]valueTipe

	var name map[string]string = map[string]string{}
	name["firstName"] = "Dio"
	name["lastName"] = "Saputra"

	fmt.Println("First Name =", name["firstName"])
	fmt.Println("Last Name =", name["lastName"])

	book := map[string]string{
		"title":  "Learn Go Programming",
		"author": "Dio Saputra",
	}

	fmt.Println("Book Title =", book["title"])
	fmt.Println("Book Author =", book["author"])

	var book2 = make(map[string]string)
	book2["title"] = "Learn Python Programming"
	book2["author"] = "Dio Saputra"
	book2["salah"] = "Ini salah"

	delete(book2, "salah")

	fmt.Println("Book2 Title =", book2["title"])
	fmt.Println("Book2 Author =", book2["author"])
}