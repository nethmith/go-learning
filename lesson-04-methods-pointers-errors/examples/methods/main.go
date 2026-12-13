package main

import "fmt"

type Vehicle struct {
	PlateNumber string
	Brand       string
	Mileage     float64
}

// Method
func (v Vehicle) Describe() string {
	return fmt.Sprintf("%s (%s), %.0f km", v.PlateNumber, v.Brand, v.Mileage)
}

type Document struct {
	Type     string
	DaysLeft int
}

func (d Document) Status() string {
	switch {
	case d.DaysLeft < 0:
		return "Expired"
	case d.DaysLeft <= 7:
		return "Urgent"
	case d.DaysLeft <= 30:
		return "Soon"
	default:
		return "OK"
	}
}

func main() {
	car := Vehicle{PlateNumber: "CAB-1234", Brand: "Toyota", Mileage: 85000}
	fmt.Println(car.Describe())

	doc := Document{Type: "Licence", DaysLeft: 12}
	fmt.Println(doc.Type, doc.Status())
}
