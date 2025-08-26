package tasks

import (
	"fmt"
	"math"
)

func IsPerfectSquare() {
	var number int64

	fmt.Print("Enter the number: ")
	fmt.Scan(&number)

	root := math.Sqrt(float64(number))

	if root == float64(int(root)) {
		fmt.Println("It is a perfect square.")
	} else {
		fmt.Println("It is not a perfect square.")
	}
}
