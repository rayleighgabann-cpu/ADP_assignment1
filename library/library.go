package library

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return errors.New("book with this ID already exists")
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("book does not exist")
	}
	if book.IsBorrowed {
		return errors.New("book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("book does not exist")
	}
	if !book.IsBorrowed {
		return errors.New("book is not borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) RunConsoleMenu() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n--- Library Menu ---")
		fmt.Println("1. Add")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("5. End")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Enter Title: ")
			scanner.Scan()
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Enter Author: ")
			scanner.Scan()
			author := strings.TrimSpace(scanner.Text())

			err := l.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully.")
			}

		case "2":
			fmt.Print("Enter Book ID to borrow: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully.")
			}

		case "3":
			fmt.Print("Enter Book ID to return: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			if err := l.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully.")
			}

		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("Available books:")
				for _, b := range books {
					fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
				}
			}

		case "5":
			return

		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
