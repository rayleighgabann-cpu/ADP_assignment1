package bank

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, name string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    name,
		Balance:       0,
		Transactions:  []Transaction{},
	}
}

func validateAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	return nil
}

func (b *BankAccount) Deposit(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func RunMenu(reader *bufio.Reader, account *BankAccount) {
	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Print("Amount: ")
			amtStr, _ := reader.ReadString('\n')
			amtStr = strings.TrimSpace(amtStr)
			amount, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			err = account.Deposit(amount)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Deposit successful.")
			}

		case "2":
			fmt.Print("Amount: ")
			amtStr, _ := reader.ReadString('\n')
			amtStr = strings.TrimSpace(amtStr)
			amount, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			err = account.Withdraw(amount)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}

		case "3":
			fmt.Printf("Current Balance: %.2f\n", account.GetBalance())

		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			} else {
				fmt.Println("=== History ===")
				for _, t := range account.Transactions {
					fmt.Printf("%s: %.2f\n", t.Type, t.Amount)
				}
			}

		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
