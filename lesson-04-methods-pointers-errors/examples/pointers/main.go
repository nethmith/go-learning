package main

import "fmt"

type Vehicle struct {
	PlateNumber string
	Mileage     float64
}

func addKmCopy(v Vehicle, km float64) {
	v.Mileage += km
}

func addKmPointer(v *Vehicle, km float64) {
	v.Mileage += km
}

func (v *Vehicle) AddMileage(km float64) {
	v.Mileage += km
}

func main() {
	car := Vehicle{PlateNumber: "CAB-1234", Mileage: 85000}

	addKmCopy(car, 500)
	fmt.Println("After Copy version: 	", car.Mileage)

	addKmPointer(&car, 500)
	fmt.Println("After Pointer version: 	", car.Mileage)

	car.AddMileage(500)
	fmt.Println("After Method: 	", car.Mileage)
}
