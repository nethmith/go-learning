package main

import "fmt"

type Vehicle struct {
	PlateNumber string
	Brand       string
	Model       string
	Year        int
	Mileage     float64
}

func main() {
	myCar := Vehicle{
		PlateNumber: "CAB-1234",
		Brand:       "Toyota",
		Model:       "Axio",
		Year:        2018,
		Mileage:     85000,
	}

	fmt.Println(myCar)
	fmt.Println(myCar.Brand, myCar.Model)

	myCar.Mileage = 86500
	fmt.Printf("%s now has %.0f km\n", myCar.PlateNumber, myCar.Mileage)

	var v2 Vehicle
	fmt.Printf("%+v\n", v2)

	v3 := myCar
	v3.PlateNumber = "KA-5678"
	fmt.Println(myCar.PlateNumber, v3.PlateNumber)
}
