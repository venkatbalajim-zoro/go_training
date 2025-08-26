package tasks

import "fmt"

func sieveOfErathosthenes(number int) bool {
	visited := make([]bool, number+1)

	if number == 1 {
		return false
	}

	for i := 2; i <= number; i++ {
		if visited[i] {
			continue
		} else {
			if i == number {
				return true
			} else {
				for j := i; j <= number; j += i {
					visited[j] = true
				}
			}
		}
	}

	return false
}

func IsPrimeNumber() {
	var number int
	fmt.Print("Enter the number: ")
	fmt.Scan(&number)

	result := sieveOfErathosthenes(number)
	if result {
		fmt.Println("It is a prime number.")
	} else {
		fmt.Println("It is not a prime number.")
	}
}
