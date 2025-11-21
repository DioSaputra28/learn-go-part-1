package main

import "fmt"

// type declaration function
type Filter func(string) string
// Ini berfungsi untuk mengatasi agar kita tidak terlalu panjang menuliskan tipe data fungsi


func sayHello(name string, filter Filter) string {
	filteredName := filter(name)
	return "Hello " + filteredName
}

func spamFilter(name string) string {
	if name == "anjing" {
		return "****"
	} else if name == "babi" {
		return "****"
	} else {
		return name
	}
}

func main() {
	// Kita bisa mengirimkan fungsi sebagai parameter asalkan sesuai dengan kontraknya
	// Pada kode ini, fungsi sayHello menerima parameter kedua bertipe fungsi yang memiliki
	// parameter string dan mengembalikan string
	// Lalu kita punya fungsi spamFilter yang sesuai dengan kontrak tersebut yaitu menerima parameter string dan mengembalikan string
	// Maka kita bisa mengirimkan fungsi spamFilter ke dalam fungsi sayHello
	fmt.Println(sayHello("Dio", spamFilter))
	fmt.Println(sayHello("anjing", spamFilter))
	fmt.Println(sayHello("babi", spamFilter))
}