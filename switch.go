package main

import "fmt"

func main() {
	name := "Guest"
	
	switch name {
	case "Dio":
		fmt.Println("Hello Dio, welcome back!")
	case "Guest":
		fmt.Println("Hello Guest, please sign up!")
	default:
		fmt.Println("Hello, who are you?")
	}

	switch lenght := len(name); lenght > 5 {
		case true:
			fmt.Println("Name is too long")
		case false:
			fmt.Println("Name length is acceptable")
	}

	length := len(name)
	switch {
	case length < 3:
		fmt.Println("Name is too short")
	case length > 10:
		fmt.Println("Name is too long")
	default:
		fmt.Println("Name length is just right")
	}
}