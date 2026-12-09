package main

import "fmt"

func main() {
	// For Loop
	for i := 1; i <= 3; i++ {
		fmt.Println("Reminder", i)
	}

	fmt.Println()

	// While Loop
	mileage := 85000
	for mileage < 100000 {
		mileage += 5000
		fmt.Println("Next service at", mileage, "km")
	}

	fmt.Println()

	// Break
	attempts := 0
	for {
		attempts++
		fmt.Println("Sending SMS... attempt", attempts)
		if attempts == 3 {
			break
		}
	}

	fmt.Println()

	// Continue
	for day := 1; day <= 5; day++ {
		if day == 3 {
			continue // Then 3 is not printed
		}
		fmt.Println("Day ", day)
	}
}
