package main

import (
	"errors"
	"fmt"
)

type Vehicle struct {
	PlateNumber string
	Brand       string
	Mileage     float64
}

func findVehicle(vehicles map[string]Vehicle, plate string) (Vehicle, error) {
	v, ok := vehicles[plate]
	if !ok {
		// If Failed,
		return Vehicle{}, fmt.Errorf("vehicle %s not found", plate)
	}
	// If Success,
	return v, nil
}

// Error return method
func (v *Vehicle) AddMileage(km float64) error {
	if km <= 0 {
		return errors.New("km must be greater than 0")
	}
	v.Mileage += km
	return nil
}

func main() {
	vehicles := map[string]Vehicle{
		"CAB-1234": {PlateNumber: "CAB-1234", Brand: "Toyota", Mileage: 85000},
	}

	v, err := findVehicle(vehicles, "CAB-1234")
	if err != nil {
		fmt.Println("Error:", err)
		return // if error occured then stop here
	}
	fmt.Println("Found:", v.Brand)

	if err := v.AddMileage(-5); err != nil {
		fmt.Println("Error:", err)
	}
	if err := v.AddMileage(500); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Mileage now:", v.Mileage)
	}

	_, err = findVehicle(vehicles, "XX-0000")
	if err != nil {
		fmt.Println("Error:", err)
	}
}
