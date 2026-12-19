package bank

import "fmt"

func RunMenu() {
	account := BankAccount{
		AccountNumber: "12345",
		HolderName:    "Anna",
		Balance:       1000,
	}

	for {
		fmt.Println("\n=== Bank Menu ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")

		fmt.Print("Choose: ")

		var choice string
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			var amount float64

			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)

			err := account.Deposit(amount)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Money deposited successfully!")
			}

		case "2":
			var amount float64

			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)

			err := account.Withdraw(amount)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Money withdrawn successfully!")
			}

		case "3":
			fmt.Println("Current balance:", account.GetBalance())

		case "4":
			account.ShowTransactions()

		case "0":
			return

		default:
			fmt.Println("Wrong choice.")
		}
	}
}
