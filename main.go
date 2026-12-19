package main

import (
	"fmt"

	"github.com/Inzhukkai/assignment1/library"
	"github.com/Inzhukkai/assignment1/shapes"
)

func main() {
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("0. Exit")

		fmt.Print("Choose: ")

		var choice string
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			library.RunMenu()

		case "2":
			shapes.PrintShapes()

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Wrong choice.")
		}
	}
}
