package main

import (
	"fmt"
)

func rotateRight(nums []int, k int) {
	if len(nums) == 0 {
		return
	}

	k %= len(nums)

	reverseRange(nums, 0, len(nums)-1)
	reverseRange(nums, 0, k-1)
	reverseRange(nums, k, len(nums)-1)
}

func reverseRange(nums []int, left, right int) {
	for left < right {
		nums[left], nums[right] = nums[right], nums[left]
		left++
		right--
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	k := 2
	rotateRight(nums, k)
	fmt.Println(nums)
}