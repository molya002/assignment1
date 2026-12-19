package library

import "fmt"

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
	books := make(map[string]Book)
	return &Library{books: books}
}

func (l *Library) AddBook(book Book) error {
	if _, exists := l.books[book.ID]; exists {
		return fmt.Errorf("book with ID already exists")
	}
	l.books[book.ID] = book
	return nil
}

func (l *Library) BorrowBook(id string) error {
	_, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book with ID not found")
	}
	book := l.books[id]
	if book.IsBorrowed {
		return fmt.Errorf("book with ID is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	_, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book with ID not found")
	}
	book := l.books[id]
	if !book.IsBorrowed {
		return fmt.Errorf("book with ID is not borrowed")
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
