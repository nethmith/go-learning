package main

import "fmt"

func vehicleAge(year int) int {
	return 2026 - year
}

func licenseStatus(daysLeft int) (string, bool) {
	if daysLeft >= 0 {
		return "Valid", true
	}
	return "Expired", false
}

func main() {
	plateNumber := "CAB-1234"
	brand := "Toyota"
	year := 2018
	mileage := 15000.5

	fmt.Printf("Plate Number: %s\n", plateNumber)
	fmt.Printf("Brand: %s\n", brand)
	fmt.Printf("Year: %d\n", year)
	fmt.Printf("Mileage: %.1f km\n", mileage)
	fmt.Printf("Vehicle Age: %d years\n", vehicleAge(year))

	status, isValid := licenseStatus(30)
	fmt.Printf("License Status: %s (valid: %t)\n", status, isValid)
}
