package main

import "fmt"

type Document struct {
	Type     string
	DaysLeft int
}

type Vehicle struct {
	PlateNumber string
	Brand       string
	Year        int
	Mileage     float64
	Documents   []Document
}

func expiredCount(v Vehicle) int {
	count := 0
	for _, d := range v.Documents {
		if d.DaysLeft < 0 {
			count++
		}
	}
	return count
}

func main() {
	vehicles := map[string]Vehicle{
		"CAB-1234": {PlateNumber: "CAB-1234", Brand: "Toyota", Year: 2018, Mileage: 85000, Documents: []Document{
			{Type: "License", DaysLeft: 12},
			{Type: "Insurance", DaysLeft: 90},
			{Type: "Emission", DaysLeft: -3},
		}},
		"KA-5678": {PlateNumber: "KA-5678", Brand: "Honda", Year: 2020, Mileage: 42000, Documents: []Document{
			{Type: "License", DaysLeft: -10},
			{Type: "Insurance", DaysLeft: 200},
		}},
		"WP-9999": {PlateNumber: "WP-9999", Brand: "Suzuki", Year: 2015, Mileage: 120000, Documents: []Document{
			{Type: "License", DaysLeft: 45},
			{Type: "Insurance", DaysLeft: 5},
			{Type: "Emission", DaysLeft: 60},
		}},
	}

	if v, ok := vehicles["CAB-1234"]; ok {
		fmt.Println("Found:", v.Brand)
		for _, d := range v.Documents {
			fmt.Printf("  %s: %d days left\n", d.Type, d.DaysLeft)
		}
	}

	if _, ok := vehicles["XX-0000"]; !ok {
		fmt.Println("Vehicle not found")
	}

	fmt.Println("--- Expired documents ---")
	for plate, v := range vehicles {
		for _, d := range v.Documents {
			if d.DaysLeft < 0 {
				fmt.Printf("%s (%s): %s expired\n", plate, v.Brand, d.Type)
			}
		}
	}

	for plate, car := range vehicles {
		car.Mileage += 500
		vehicles[plate] = car
	}
	fmt.Println("--- Mileage after +500 ---")
	fmt.Println("CAB-1234:", vehicles["CAB-1234"].Mileage)
	fmt.Println("KA-5678:", vehicles["KA-5678"].Mileage)
	fmt.Println("WP-9999:", vehicles["WP-9999"].Mileage)

	fmt.Println("--- Expired count ---")
	for plate, car := range vehicles {
		fmt.Printf("%s: %d expired\n", plate, expiredCount(car))
	}
}
