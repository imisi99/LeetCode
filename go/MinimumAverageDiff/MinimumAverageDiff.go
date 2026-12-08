package main

import (
	"fmt"
	"math"
)

// Time -> 0(N) Space -> 0(N)
func minimumAverageDifference(nums []int) int {
	right := make([]int, len(nums))
	left := make([]int, len(nums))
	total := 0
	count := 0
	for i := len(nums) - 1; i >= 0; i-- {
		if count != 0 {
			right[i] = total / count
		}
		total += nums[i]
		count++
	}
	start := 0
	for i := range nums {
		start += nums[i]
		left[i] = start / (i + 1)
	}
	minVal := math.MaxInt
	idx := -1

	for i := range nums {
		diff := left[i] - right[i]
		if diff < 0 {
			diff *= -1
		}

		if diff < minVal {
			minVal = diff
			idx = i
		}
	}

	return idx
}

func main() {
	fmt.Println(minimumAverageDifference([]int{2, 5, 3, 9, 5, 3}))
	fmt.Println(minimumAverageDifference([]int{0}))
	fmt.Println(minimumAverageDifference([]int{1, 2, 3, 4, 5}))
}
