package library

import (
	"bufio"
	"fmt"
	"os"
)

func RunMenu() {
	library := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		fmt.Print("Choose: ")
		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			fmt.Print("ID: ")
			scanner.Scan()
			id := scanner.Text()

			fmt.Print("Title: ")
			scanner.Scan()
			title := scanner.Text()

			fmt.Print("Author: ")
			scanner.Scan()
			author := scanner.Text()

			book := Book{
				ID:         id,
				Title:      title,
				Author:     author,
				IsBorrowed: false,
			}

			err := library.AddBook(book)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			scanner.Scan()
			id := scanner.Text()

			err := library.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			scanner.Scan()
			id := scanner.Text()

			err := library.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := library.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				for _, book := range books {
					fmt.Println("ID:", book.ID)
					fmt.Println("Title:", book.Title)
					fmt.Println("Author:", book.Author)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Wrong choice.")
		}
	}
}


