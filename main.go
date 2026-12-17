package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/YERZHAN_MOLDIR/assignment1/library"
	"github.com/YERZHAN_MOLDIR/assignment1/shapes"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	books := library.NewLibrary()

	for {
		menu()
		if !input.Scan() {
			return
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			library.RunMenu(input, books)
		case "2":
			shapes.PrintExamples()
		case "3", "4":
			fmt.Println("This exercise is still in progress.")
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func menu() {
	fmt.Println("\nMenu")
	fmt.Println("1. Library")
	fmt.Println("2. Shapes")
	fmt.Println("3. Company")
	fmt.Println("4. Bank")
	fmt.Println("0. Exit")
	fmt.Print("> ")
}
