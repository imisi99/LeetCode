package main

import "fmt"

// Time -> 0(N + M) Space -> 0(M+N)
func arrayChange(nums []int, operations [][]int) []int {
	cache := make(map[int]int, 0)
	for i, v := range nums {
		cache[v] = i
	}

	for _, op := range operations {
		old, newV := op[0], op[1]
		idx := cache[old]
		nums[idx] = newV
		cache[newV] = idx
	}
	return nums
}

func main() {
	fmt.Println(arrayChange([]int{1, 2, 4, 6}, [][]int{{1, 3}, {4, 7}, {6, 1}}))
	fmt.Println(arrayChange([]int{1, 2}, [][]int{{1, 3}, {2, 1}, {3, 2}}))
}
