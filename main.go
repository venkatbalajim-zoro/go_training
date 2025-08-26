package main

import (
	"fmt"
	"training/tasks"
)

func main() {
	fmt.Printf("WELCOME TO THE MF BACKEND TASKS PROGRAM\n\n")

	menu := map[int]string{
		1: "Find rank based on average of marks",
		2: "Check if a number is perfect square",
		3: "Check if a number is prime number",
		4: "Print all prime numbers witin 300",
		5: "Capitalise the given name",
		6: "Students management system",
		0: "Exit the program",
	}
	for i := 0; i <= 6; i++ {
		fmt.Printf("Task %d - %s\n", i, menu[i])
	}

	option := -1

outer:
	for {
		fmt.Print("\nEnter the task ID: ")
		fmt.Scan(&option)

		switch option {
		case 1:
			tasks.FindRank()
		case 2:
			tasks.IsPerfectSquare()
		case 3:
			tasks.IsPrimeNumber()
		case 4:
			tasks.PrintPrimes()
		case 5:
			tasks.CapitalizeName()
		case 6:
			tasks.StudentsManagement()
		case 0:
			break outer
		default:
			fmt.Println("Invalid option")
		}
	}
}
