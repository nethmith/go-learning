package main

import "fmt"

func processVehicle(plate string) {
	fmt.Println("Start:", plate)
	defer fmt.Println("Done:", plate)

	fmt.Println("Checking documents...")
	fmt.Println("Sending reminder...")
}

func main() {
	processVehicle("CAB-1234")

	fmt.Println("--- several defers ---")
	defer fmt.Println("defer 1")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3")
	fmt.Println("end of main")
}
