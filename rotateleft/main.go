package main

import (
	"fmt"
)

func rotateLeft(nums []int) {
	if len(nums) == 0 {
		return
	}
	first := nums[0]
	for i := 0; i < len(nums)-1; i++ {
		nums[i] = nums[i+1]
	}
	nums[len(nums)-1] = first
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	rotateLeft(nums)
	fmt.Println(nums)
}