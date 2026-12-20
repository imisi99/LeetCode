package main

import (
	"fmt"
	"math"
)

// Time -> 0(N^2) Space -> 0(1)
func subArrayRanges(nums []int) int64 {
	var sum int64
	for i := range nums {
		lrg := math.MinInt
		sml := math.MaxInt
		for j := i; j < len(nums); j++ {
			val := nums[j]
			if val > lrg {
				lrg = val
			}
			if val < sml {
				sml = val
			}
			sum += int64(lrg - sml)
		}
	}

	return sum
}

func main() {
	fmt.Println(subArrayRanges([]int{1, 2, 3}))
	fmt.Println(subArrayRanges([]int{1, 3, 3}))
	fmt.Println(subArrayRanges([]int{4, -2, -3, 4, 1}))
}
