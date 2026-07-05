package main

import (
	"fmt"
)

func mergeSorted(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	for i < len(a) {
		result = append(result, a[i])
		i++
	}

	for j < len(b) {
		result = append(result, b[j])
		j++
	}

	return result
}
func main() {
	a := []int{1, 3, 5, 7}
	b := []int{2, 4, 6, 8}

	merged := mergeSorted(a, b)
	fmt.Println(merged)
}