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

func (d Document) IsExpired() bool {
	return d.DaysLeft < 0
}

func (v Vehicle) ExpiredCount() int {
	count := 0
	for _, d := range v.Documents {
		if d.IsExpired() {
			count++
		}
	}
	return count
}

func (v *Vehicle) AddMileage(km float64) {
	v.Mileage += km
}

func main() {
	car := Vehicle{
		PlateNumber: "CAB-1234",
		Brand:       "Toyota",
		Year:        2018,
		Mileage:     85000,
		Documents: []Document{
			{Type: "License", DaysLeft: 12},
			{Type: "Insurance", DaysLeft: 90},
			{Type: "Emission", DaysLeft: -3},
		},
	}

	car.AddMileage(500)
	fmt.Println("Mileage:", car.Mileage)

	fmt.Println("Expired documents:", car.ExpiredCount())
}
