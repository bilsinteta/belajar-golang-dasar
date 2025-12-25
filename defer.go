package main

import "fmt"

func logging() {
	fmt.Println("selesai memangil function")
}

func runApplication() {
	defer logging()
	fmt.Println("run application")
}

func main() {
	runApplication()
}
