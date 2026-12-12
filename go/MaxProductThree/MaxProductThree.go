package main

import (
	"fmt"
)

// Time -> 0(n) Space -> 0(1)
func maxProduct(nums []int) int64 {
	temp := 0
	firstIdx := -1
	for i := range nums {
		if nums[i] < 0 {
			nums[i] *= -1
		}
		if nums[i] > temp {
			temp = nums[i]
			firstIdx = i
		}
	}

	temp = 0
	secondIdx := -1
	for i := range nums {
		if nums[i] > temp && i != firstIdx {
			temp = nums[i]
			secondIdx = i
		}
	}

	if firstIdx == -1 || secondIdx == -1 {
		return 0
	}

	val := 1
	val *= nums[firstIdx]
	val *= nums[secondIdx]
	val *= 100000

	return int64(val)
}

func main() {
	fmt.Println(maxProduct([]int{-5, 7, 0}))
	fmt.Println(maxProduct([]int{-4, -2, -1, -3}))
	fmt.Println(maxProduct([]int{10, 0, 0}))
}
