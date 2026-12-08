package main

import "fmt"

func nextServiceKm(currentKm int, interval int) int {
	return currentKm + interval
}

// Function can return multiple values
func serviceCost(labour float64, parts float64) (float64, float64) {
	total := labour + parts
	tax := total * 0.18
	return total, tax
}

func main() {
	next := nextServiceKm(85000, 5000)
	fmt.Println("Next service at:", next, "km")

	total, tax := serviceCost(4500, 12000)
	fmt.Println("Total:", total, "Tax:", tax)
}
