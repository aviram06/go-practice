package main

import (
	"fmt"
)

func moveZeros(nums []int) {
	nonZeroIndex := 0

	for _, num := range nums {
		if num != 0 {
			nums[nonZeroIndex] = num
			nonZeroIndex++
		}
	}

	for i := nonZeroIndex; i < len(nums); i++ {
		nums[i] = 0
	}
}

func main() {
	nums := []int{0, 1, 0, 3, 12}

	moveZeros(nums)

	fmt.Println(nums)
}