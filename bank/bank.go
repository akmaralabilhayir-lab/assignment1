package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}

	a.Balance += amount
	a.transactions = append(
		a.transactions,
		fmt.Sprintf("Deposit: %.2f", amount),
	)

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}

	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}

	a.Balance -= amount
	a.transactions = append(
		a.transactions,
		fmt.Sprintf("Withdrawal: %.2f", amount),
	)

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) GetTransactions() []string {
	return a.transactions
}
