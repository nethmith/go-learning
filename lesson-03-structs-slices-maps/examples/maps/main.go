package main

import "fmt"

type Vehicle struct {
	Brand string
	Year  int
}

func main() {
	// map[keyType]valueType
	vehicles := map[string]Vehicle{
		"CAB-1234": {Brand: "Toyota", Year: 2018},
		"KA-5678":  {Brand: "Honda", Year: 2020},
	}

	vehicles["WP-9999"] = Vehicle{Brand: "Nissan", Year: 2019} // Add a new value
	fmt.Println(len(vehicles))
	fmt.Println(vehicles["CAB-1234"])

	// "comma OK" pattern
	v, ok := vehicles["XX-0000"]
	if ok {
		fmt.Println("Found vehicle:", v)
	}

	// inside the if
	if v, ok := vehicles["KA-5678"]; ok {
		fmt.Println("Found vehicle:", v.Brand)
	}

	delete(vehicles, "WP-9999") // Remove a value

	for plate, v := range vehicles {
		fmt.Println(plate, v.Brand)
	}

	// Using make key, create an empty map and add values to it
	counts := make(map[string]int)
	counts["Toyota"]++ // Increment the value from 0
	counts["Toyota"]++
	counts["Honda"]++
	fmt.Println(counts) // map[Honda:1 Toyota:2]
}
