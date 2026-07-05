package main

import (
	"fmt"
	"errors"
)

func secondLargest(nums []int) (int, error) {
	if len(nums) < 2 {
		return 0, errors.New("not enough elements")
	}

	largest := nums[0]
	var second int
	foundSecond := false

	for _, num := range nums[1:] {
		if num > largest {
			second = largest
			largest = num
			foundSecond = true
		} else if num < largest && (!foundSecond || num > second) {
			second = num
			foundSecond = true
		}
	}

	if !foundSecond {
		return 0, errors.New("no distinct second largest element")
	}

	return second, nil
}

func main() {
	nums := []int{55, 35, 40, 20, 50}
	silver, err := secondLargest(nums)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Second largest number is:", silver)
	}
}