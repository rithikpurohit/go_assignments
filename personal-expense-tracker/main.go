package main

import "fmt"

type Expense struct {
	ID          int
	Amount      float64
	Description string
	Category    string
}

func main() {
	expenses := []Expense{}
	for {
		fmt.Println("---------Personal Expense Tracker---------")
		fmt.Println("1. Add a new expense")
		fmt.Println("2. View all expenses")
		fmt.Println("3. Exit")
		fmt.Println("--------------------------------")

		fmt.Print("Enter your choice: ")
		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			addExpense(&expenses)
		case 2:
			viewExpenses(&expenses)
		case 3:
			fmt.Println("Exiting...")
			return
		}
	}
}
func addExpense(expenses *[]Expense) {
	fmt.Println("Enter the expense details:")

	fmt.Print("Amount: ")
	var amount float64
	fmt.Scanln(&amount)

	fmt.Print("Description: ")
	var description string
	fmt.Scanln(&description)

	fmt.Print("Category: ")
	var category string
	fmt.Scanln(&category)

	*expenses = append(*expenses, Expense{ID: len(*expenses) + 1, Amount: amount, Description: description, Category: category})
}

func viewExpenses(expenses *[]Expense) {
	fmt.Println("All expenses:")
	for _, expense := range *expenses {
		fmt.Printf("ID: %d, Amount: %f, Description: %s, Category: %s\n", expense.ID, expense.Amount, expense.Description, expense.Category)
	}
}
