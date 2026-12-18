package main

import (
	"fmt"
	"math"
)

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)

	// P[j] = sum of nums[0..j-1], C[j] = sum of cost[0..j-1]
	P := make([]int64, n+1)
	C := make([]int64, n+1)
	for i := range n {
		P[i+1] = P[i] + int64(nums[i])
		C[i+1] = C[i] + int64(cost[i])
	}

	// dp[r] = minimum cost to split the first r elements
	dp := make([]int64, n+1)
	for i := range dp {
		dp[i] = math.MaxInt64
	}
	dp[0] = 0

	K := int64(k)
	for r := 1; r <= n; r++ {
		for l := 0; l < r; l++ {
			// last subarray is nums[l..r-1]
			c := dp[l] + P[r]*(C[r]-C[l]) + K*(C[n]-C[l])
			if c < dp[r] {
				dp[r] = c
			}
		}
	}
	return dp[n]
}

func main() {
	fmt.Println(minimumCost([]int{3, 1, 4}, []int{4, 6, 6}, 1))                                       // 110
	fmt.Println(minimumCost([]int{4, 8, 5, 1, 14, 2, 2, 12, 1}, []int{7, 2, 8, 4, 2, 2, 1, 1, 2}, 7)) // 985
}
