package bank

import "fmt"

// BankAccount stores information about a bank account
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

// Deposit adds money to the account
func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	b.Balance += amount

	transaction := fmt.Sprintf("Deposited: %.2f", amount)
	b.Transactions = append(b.Transactions, transaction)

	return nil
}

// Withdraw takes money from the account
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	if amount > b.Balance {
		return fmt.Errorf("not enough money")
	}

	b.Balance -= amount

	transaction := fmt.Sprintf("Withdrawn: %.2f", amount)
	b.Transactions = append(b.Transactions, transaction)

	return nil
}

// GetBalance returns the current balance
func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

// ShowTransactions prints transaction history
func (b *BankAccount) ShowTransactions() {
	fmt.Println("\nTransaction History:")

	for _, transaction := range b.Transactions {
		fmt.Println(transaction)
	}
}
