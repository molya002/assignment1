package main

import (
	"fmt"

	"github.com/YERZHAN_MOLDIR/assignment1/bank"
	"github.com/YERZHAN_MOLDIR/assignment1/company"
	"github.com/YERZHAN_MOLDIR/assignment1/library"
	"github.com/YERZHAN_MOLDIR/assignment1/shapes"
)

func main() {
	books := library.NewLibrary()
	account := &bank.BankAccount{AccountNumber: "1", HolderName: "Account holder"}

	for {
		menu()
		choice, ok := library.ReadLine("> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			library.RunMenu(books)
		case "2":
			shapes.PrintExamples()
		case "3":
			staff := company.NewCompany()
			staff.AddEmployee(1, company.FullTimeEmployee{ID: 1, Name: "Employee 1", MonthlySalary: 250000})
			staff.AddEmployee(2, company.PartTimeEmployee{ID: 2, Name: "Employee 2", HourlyRate: 2000, HoursWorked: 15})
			staff.ListEmployees()
		case "4":
			bank.RunMenu(library.ReadLine, account)
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func menu() {
	fmt.Println(`
Menu
1. Library
2. Shapes
3. Company
4. Bank
0. Exit`)
}
