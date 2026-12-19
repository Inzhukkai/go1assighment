package main

import (
	"fmt"

	"github.com/Inzhukkai/assignment1/bank"
	"github.com/Inzhukkai/assignment1/company"
	"github.com/Inzhukkai/assignment1/library"
	"github.com/Inzhukkai/assignment1/shapes"
)

func main() {
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		fmt.Print("Choose: ")

		var choice string
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			library.RunMenu()

		case "2":
			shapes.PrintShapes()

		case "3":
			c := company.NewCompany()

			employee1 := company.FullTimeEmployee{
				ID:            1,
				Name:          "Anna",
				MonthlySalary: 300000,
			}

			employee2 := company.PartTimeEmployee{
				ID:          2,
				Name:        "Alex",
				HourlyRate:  2000,
				HoursWorked: 40,
			}

			c.AddEmployee(1, employee1)
			c.AddEmployee(2, employee2)

			c.ListEmployees()

		case "4":
			bank.RunMenu()

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Wrong choice.")
		}
	}
}
