package tasks

import "fmt"

func FindRank() {
	var test, midterm, endterm float64

	fmt.Print("Enter the test score: ")
	fmt.Scan(&test)
	fmt.Print("Enter the mid-term score: ")
	fmt.Scan(&midterm)
	fmt.Print("Enter the end-term score: ")
	fmt.Scan(&endterm)

	average := (test + midterm + endterm) / 3
	var grade byte

	if average >= 9.0 {
		grade = 'A'
	} else if average >= 7.0 {
		grade = 'B'
	} else if average >= 5.0 {
		grade = 'C'
	} else {
		grade = 'D'
	}

	fmt.Printf("Average score: %.2f\nGrade: %c\n", average, grade)
}
