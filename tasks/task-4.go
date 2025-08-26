package tasks

import "fmt"

func PrintPrimes() {
	visited := make([]bool, 301)
	result := make([]int, 0)

	for i := 2; i <= 300; i++ {
		if visited[i] {
			continue
		} else {
			result = append(result, i)
			for j := i; j <= 300; j += i {
				visited[j] = true
			}
		}
	}

	fmt.Println(result)
}
