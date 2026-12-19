package library

import (
	"fmt"
	"os"
	"strings"
)

func RunMenu(books *Library) {
	for {
		fmt.Println("\nLibrary")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice, ok := ReadLine("> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			id, ok := ReadLine("ID: ")
			if !ok {
				return
			}
			title, ok := ReadLine("Title: ")
			if !ok {
				return
			}
			author, ok := ReadLine("Author: ")
			if !ok {
				return
			}
			printResult(books.AddBook(Book{ID: id, Title: title, Author: author}), "Book added.")
		case "2", "3":
			id, ok := ReadLine("ID: ")
			if !ok {
				return
			}
			if choice == "2" {
				printResult(books.BorrowBook(id), "Book borrowed.")
			} else {
				printResult(books.ReturnBook(id), "Book returned.")
			}
		case "4":
			available := books.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range available {
				fmt.Println(book.ID, "|", book.Title, "|", book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func ReadLine(prompt string) (string, bool) {
	fmt.Print(prompt)
	var line []byte
	var character [1]byte

	for {
		n, _ := os.Stdin.Read(character[:])
		if n == 0 {
			return strings.TrimSpace(string(line)), len(line) > 0
		}

		if character[0] == '\n' {
			return strings.TrimSpace(string(line)), true
		}

		line = append(line, character[0])
	}
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}
