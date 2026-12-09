package main

import "fmt"

func main() {
	docType := "insurance"

	switch docType {
	case "license":
		fmt.Println("📄  Revenue License")
	case "insurance":
		fmt.Println("🛡️  Insurance")
	case "emission", "eco-test": // For the one value, many values can be used
		fmt.Println("💨  Emission Test")
	default:
		fmt.Println("❓ 	Unknown document")
	}

	fmt.Println()

	daysLeft := 27
	switch {
	case daysLeft < 0:
		fmt.Println("EXPIRED")
	case daysLeft <= 7:
		fmt.Println("URGENT")
	case daysLeft <= 30:
		fmt.Println("SOON")
	default:
		fmt.Println("OK")
	}
}
