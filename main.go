package main

import (
	"ADP_assignment1/bank"
	"ADP_assignment1/company"
	"ADP_assignment1/library"
	"ADP_assignment1/shapes"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	lib := library.NewLibrary()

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
			lib.RunConsoleMenu()
		case "2":
			shapes.RunShapesDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(reader)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
