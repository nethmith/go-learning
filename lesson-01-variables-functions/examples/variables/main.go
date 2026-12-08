package main

import "fmt"

func main() {
	// Method 01 - Using var keyword with explicit type
	var brand string = "Toyota"
	var year int = 2018

	// Method 02 := Short way
	model := "Axio"
	mileage := 15000.5
	isInsured := true

	fmt.Println(brand, model, year)
	fmt.Printf("Mileage: %.1f km, Insured: %t\n", mileage, isInsured)
}
