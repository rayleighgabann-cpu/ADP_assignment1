package library

import (
	"bufio"
	"errors"
	"fmt"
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
	if b.ID == "" {
		return errors.New("book ID cannot be empty")
	}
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

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func (l *Library) RunConsoleMenu(reader *bufio.Reader) {
	for {
		fmt.Println("\n--- Library Menu ---")
		fmt.Println("1. Add")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			id := readLine(reader, "Enter ID: ")

			title := readLine(reader, "Enter Title: ")

			author := readLine(reader, "Enter Author: ")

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
			id := readLine(reader, "Enter Book ID to borrow: ")

			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully.")
			}

		case "3":
			id := readLine(reader, "Enter Book ID to return: ")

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

		case "0":
			return

		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
