package main

import (
	"fmt"

	"github.com/akmaralabilhayir-lab/assignment1/bank"
	"github.com/akmaralabilhayir-lab/assignment1/company"
	"github.com/akmaralabilhayir-lab/assignment1/library"
	"github.com/akmaralabilhayir-lab/assignment1/shapes"
)

func main() {

	lib := library.NewLibrary()

	account := &bank.BankAccount{
		AccountNumber: "A1",
		HolderName:    "Akmaral",
	}

	for {
		fmt.Println("\nAssignment 1")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		var choice int
		fmt.Print("Choose an option: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			libraryMenu(lib)
		case 2:
			showShapes()
		case 3:
			showCompany()
		case 4:
			bankMenu(account)
		case 0:
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("\nLibrary Management System")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")

		var choice int
		fmt.Print("Choose an option: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var id, title, author string

			fmt.Print("Book ID: ")
			fmt.Scan(&id)

			fmt.Print("Title: ")
			fmt.Scan(&title)

			fmt.Print("Author: ")
			fmt.Scan(&author)

			book := library.Book{
				ID:     id,
				Title:  title,
				Author: author,
			}

			err := lib.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added")
			}

		case 2:
			var id string

			fmt.Print("Book ID: ")
			fmt.Scan(&id)

			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed")
			}

		case 3:
			var id string

			fmt.Print("Book ID: ")
			fmt.Scan(&id)

			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned")
			}

		case 4:
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books")
			}

			for _, book := range books {
				fmt.Printf("%s: %s by %s\n", book.ID, book.Title, book.Author)
			}

		case 0:
			return

		default:
			fmt.Println("Unknown option")
		}
	}
}

func showShapes() {
	shapeList := []shapes.Shape{
		shapes.Rectangle{Width: 3, Height: 4},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, shape := range shapeList {
		fmt.Printf(
			"%s area: %.2f perimeter: %.2f\n",
			shapeName(shape),
			shape.Area(),
			shape.Perimeter(),
		)
	}
}

func shapeName(shape shapes.Shape) string {
	switch shape.(type) {
	case shapes.Rectangle:
		return "Rectangle"
	case shapes.Circle:
		return "Circle"
	case shapes.Square:
		return "Square"
	case shapes.Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Println("\nBank Account")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		var choice int
		fmt.Print("Choose an option: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var amount float64

			fmt.Print("Deposit amount: ")
			fmt.Scan(&amount)

			err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful")
			}

		case 2:
			var amount float64

			fmt.Print("Withdrawal amount: ")
			fmt.Scan(&amount)

			err := account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful")
			}

		case 3:
			fmt.Printf("Balance: %.2f\n", account.GetBalance())

		case 4:
			transactions := account.GetTransactions()

			if len(transactions) == 0 {
				fmt.Println("No transactions")
			}

			for _, transaction := range transactions {
				fmt.Println(transaction)
			}

		case 0:
			return

		default:
			fmt.Println("Unknown option")
		}
	}
}

func showCompany() {
	c := company.NewCompany()

	fullTime := company.FullTimeEmployee{
		ID:            1,
		Name:          "Akmaral",
		MonthlySalary: 300000,
	}

	partTime := company.PartTimeEmployee{
		ID:          2,
		Name:        "Aldina",
		HourlyRate:  2000,
		HoursWorked: 80,
	}

	if err := c.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
	}

	if err := c.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
