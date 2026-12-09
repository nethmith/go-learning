package main

import "fmt"

func main() {
	daysLeft := 12

	if daysLeft < 0 {
		fmt.Println("❌ Expired! Renew immediately.")
	} else if daysLeft <= 30 {
		fmt.Println("⚠️ 	Expiring soon:", daysLeft, "days left")
	} else {
		fmt.Println("✅ 		Valid")
	}

	if km := 92000; km >= 90000 {
		fmt.Println("🔧 	Service due! Mileage:", km)
	}

}
