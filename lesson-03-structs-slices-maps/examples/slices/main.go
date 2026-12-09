package main

import "fmt"

type Document struct {
	Type     string
	DaysLeft int
}

func main() {
	plates := []string{"CAB-1234", "KA-5678"}
	plates = append(plates, "KAB-9876") // append adds a new element to the slice

	fmt.Println(plates, len(plates))
	fmt.Println(plates[0], plates[len(plates)-1])

	docs := []Document{
		{Type: "License", DaysLeft: 12},
		{Type: "Insurance", DaysLeft: 90},
	}
	docs = append(docs, Document{Type: "Emission", DaysLeft: -3})

	// Range over the slice of structs
	for i, d := range docs {
		fmt.Println(i, d.Type, d.DaysLeft)
	}

	for _, d := range docs {
		if d.DaysLeft < 0 {
			fmt.Println("Expired:", d.Type)
		}
	}

	fmt.Println(plates[1:3])

	var empty []string
	fmt.Println(empty == nil, len(empty))
	empty = append(empty, "first")
	fmt.Println(empty)

	for i := range docs {
		docs[i].DaysLeft -= 1
	}
	fmt.Println(docs)
}
