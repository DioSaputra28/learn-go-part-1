package main

import "fmt"

func getGoodBye() string {
	return "Good Bye"
}

func main() {
	fmt.Println(getGoodBye())
	goodbye := getGoodBye
	fmt.Println(goodbye())
}