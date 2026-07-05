package main

import (
	"fmt"
)

func findMissingNumber(nums []int) int {
	n := len(nums)
	expectedSum := n * (n + 1) / 2
	actualSum := 0

	for _, num := range nums {
		actualSum += num
	}

	return expectedSum - actualSum
}

func main(){
	nums := []int{3, 0, 1}
	missingNumber := findMissingNumber(nums)
	fmt.Println(missingNumber)

}