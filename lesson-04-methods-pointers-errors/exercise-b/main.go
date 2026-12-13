package main

import (
	"errors"
	"fmt"
)

// ErrNotFound: errors.New("vehicle not found")
var ErrNotFound = errors.New("vehicle not found")

type Vehicle struct {
	PlateNumber string
	Brand       string
	Mileage     float64
}

// If km <= 0 error return mileage add nil return
func (v *Vehicle) AddMileage(km float64) error {
	if km <= 0 {
		return errors.New("km must be greater than 0")
	}
	v.Mileage += km
	return nil
}

// Then (nil, fmt.Errorf("plate %s: %w", plate, ErrNotFound))
func findVehicle(vehicles map[string]*Vehicle, plate string) (*Vehicle, error) {
	v, ok := vehicles[plate]
	if !ok {
		return nil, fmt.Errorf("plate %s: %w", plate, ErrNotFound)
	}
	return v, nil
}

func main() {
	defer fmt.Println("Program finished")

	vehicles := map[string]*Vehicle{
		"CAB-1234": {PlateNumber: "CAB-1234", Brand: "Toyota", Mileage: 85000},
		"KA-5678":  {PlateNumber: "KA-5678", Brand: "Honda", Mileage: 42000},
	}

	v, err := findVehicle(vehicles, "CAB-1234")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if err := v.AddMileage(500); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Mileage now:", v.Mileage)
	}
	if err := v.AddMileage(-10); err != nil {
		fmt.Println("Error:", err)
	}

	_, err = findVehicle(vehicles, "XX-0000")
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Vehicle not found, please check the plate number:", err)
	}
	_ = vehicles
}
