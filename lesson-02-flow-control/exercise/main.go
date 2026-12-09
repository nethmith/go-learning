package main

import "fmt"

func reminderLevel(daysLeft int) string {
	switch {
	case daysLeft < 0:
		return "Expired"
	case daysLeft <= 7:
		return "Urgent"
	case daysLeft <= 30:
		return "Soon"
	default:
		return "OK"
	}
}

func serviceInterval(fuelType string) int {
	switch fuelType {
	case "petrol", "hybrid":
		return 5000
	case "diesel":
		return 7500
	case "electric":
		return 15000
	default:
		return 0
	}
}

func main() {
	for daysLeft := -10; daysLeft <= 50; daysLeft += 15 {
		fmt.Printf("%d days → %s\n", daysLeft, reminderLevel(daysLeft))
	}

	fmt.Println("\nFuel type service intervals:", serviceInterval("petrol"), serviceInterval("diesel"), serviceInterval("electric"))
	fmt.Println()

	currentKm := 83500
	interval := 5000
	for i := 1; i <= 5; i++ {
		currentKm += interval
		if i%3 == 0 {
			fmt.Println("Service", i, ":", currentKm, "km", "🔧 Major service!")
		} else {
			fmt.Println("Service", i, ":", currentKm, "km")
		}
	}

}
