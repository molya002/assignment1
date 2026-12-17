package library

import (
	"bufio"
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
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book with ID %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book with ID %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book with ID %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book with ID %s is not borrowed", id)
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

func RunMenu(input *bufio.Scanner, library *Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice, ok := readLine(input, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			id, ok := readLine(input, "ID: ")
			if !ok {
				return
			}
			title, ok := readLine(input, "Title: ")
			if !ok {
				return
			}
			author, ok := readLine(input, "Author: ")
			if !ok {
				return
			}
			printResult(library.AddBook(Book{ID: id, Title: title, Author: author}), "Book added.")
		case "2", "3":
			id, ok := readLine(input, "ID: ")
			if !ok {
				return
			}
			if choice == "2" {
				printResult(library.BorrowBook(id), "Book borrowed.")
			} else {
				printResult(library.ReturnBook(id), "Book returned.")
			}
		case "4":
			available := library.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range available {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func readLine(input *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !input.Scan() {
		return "", false
	}
	return strings.TrimSpace(input.Text()), true
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}
