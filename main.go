package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/nuraziz/assignment1/bank"
	"github.com/nuraziz/assignment1/company"
	"github.com/nuraziz/assignment1/library"
	"github.com/nuraziz/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	lib := library.NewLibrary()
	account := bank.NewBankAccount("123456", "John Doe")

	for {
		fmt.Println("\n=== Main Menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			lib.RunConsoleMenu(reader)
		case "2":
			shapes.RunShapesDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(reader, account)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
