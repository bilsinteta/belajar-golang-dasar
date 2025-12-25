package main

import "fmt"

func main()  {
	const firstName string = "Eko"
	const lastName = "Khannedy"

	fmt.Println(firstName)
	fmt.Println(lastName)

	// error
	// firstName = "Budi"
	// lastName = "Joko"
}