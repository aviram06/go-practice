package main

import (
	"fmt"
)

func findfrequency(nums []int) map[int]int {
	frequencyMap := make(map[int]int)
	for _, num := range nums {
		frequencyMap[num]++
	}
	return frequencyMap
}

func nonRepeat(frequencyMap map[int]int) int {
	for num, freq := range frequencyMap {
		if freq == 1 {
			return num
		}
	}
	return 0
}

func mostFrequent(nums []int) int {
	freq := make(map[int]int)

	result := nums[0]
	maxCount := 0

	for _, num := range nums {
		freq[num]++

		if freq[num] > maxCount {
			maxCount = freq[num]
			result = num
		}
	}

	return result
}

func main() {
	nums := []int{1, 2, 2, 3, 3, 3}
	numFrequency := findfrequency(nums)
	nonRepeat := nonRepeat(numFrequency)
	fmt.Println(numFrequency) 
	fmt.Println(nonRepeat)
	mostFrequent := mostFrequent(nums)
	fmt.Println(mostFrequent)
}