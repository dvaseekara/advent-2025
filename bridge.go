package main

import (
	"day1"
	"fmt"
	"log"
)

func main() {
	//Initialize Log
	log.SetPrefix("Advent: ")
	log.SetFlags(0)

	// Solve Day 1
	solution, err := day1.Solve("problemcase")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Day 1 Solution:", solution)
}
