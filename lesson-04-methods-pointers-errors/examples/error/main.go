package main

import (
	"errors"
	"fmt"
)

// package-level variable
var ErrNotFound = errors.New("vehicle not found")

type Vehicle struct {
	Brand string
}

func findVehicle(vehicles map[string]Vehicle, plate string) (Vehicle, error) {
	v, ok := vehicles[plate]
	if !ok {
		// %w: ErrNotFound error message
		return Vehicle{}, fmt.Errorf("plate %s: %w", plate, ErrNotFound)
	}
	return v, nil
}

func main() {
	vehicles := map[string]Vehicle{"CAB-1234": {Brand: "Toyota"}}

	_, err := findVehicle(vehicles, "XX-0000")
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Handled not-found:", err)
	} else if err != nil {
		fmt.Println("Other error:", err)
	}
}
