package bank

import (
	"fmt"
	"math"
	"strconv"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []float64
}

func (account *BankAccount) Deposit(amount float64) error {
	if !(amount > 0) || math.IsInf(account.Balance+amount, 0) {
		return fmt.Errorf("invalid deposit amount")
	}
	account.Balance += amount
	account.Transactions = append(account.Transactions, amount)
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	if !(amount > 0 && amount <= account.Balance) {
		return fmt.Errorf("invalid withdrawal amount or insufficient balance")
	}
	account.Balance -= amount
	account.Transactions = append(account.Transactions, -amount)
	return nil
}

func (account *BankAccount) GetBalance() float64 {
	return account.Balance
}

func RunMenu(readLine func(string) (string, bool), account *BankAccount) {
	for {
		fmt.Println("\nBank")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. History  0. Back")

		choice, ok := readLine("> ")
		if !ok {
			return
		}

		switch choice {
		case "1", "2":
			text, ok := readLine("Amount: ")
			if !ok {
				return
			}

			amount, err := strconv.ParseFloat(text, 64)
			if err != nil {
				fmt.Println("Enter a valid number.")
				continue
			}
			if choice == "1" {
				err = account.Deposit(amount)
			} else {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			}
		case "3":
			fmt.Println("Balance:", account.GetBalance())
		case "4":
			fmt.Println("History (+ deposit, - withdrawal):", account.Transactions)
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
