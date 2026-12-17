package main

func longestArithmetic(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	f := make([]int, n) // longest arithmetic subarray ending at i
	g := make([]int, n) // longest arithmetic subarray starting at i

	f[0], f[1] = 1, 2
	for i := 2; i < n; i++ {
		if nums[i]-nums[i-1] == nums[i-1]-nums[i-2] {
			f[i] = f[i-1] + 1
		} else {
			f[i] = 2
		}
	}

	g[n-1], g[n-2] = 1, 2
	for i := n - 3; i >= 0; i-- {
		if nums[i+1]-nums[i] == nums[i+2]-nums[i+1] {
			g[i] = g[i+1] + 1
		} else {
			g[i] = 2
		}
	}

	ans := 0
	for i := range n {
		ans = max(ans, f[i]) // no change needed
	}

	for i := range n {
		if i > 0 {
			ans = max(ans, f[i-1]+1) // extend left run
		}
		if i < n-1 {
			ans = max(ans, g[i+1]+1) // extend right run
		}
		if i > 0 && i < n-1 && (nums[i+1]-nums[i-1])%2 == 0 {
			d := (nums[i+1] - nums[i-1]) / 2 // value nums[i] must be set to bridge
			l, r := 1, 1
			if i >= 2 && nums[i-1]-nums[i-2] == d {
				l = f[i-1]
			}
			if i+2 < n && nums[i+2]-nums[i+1] == d {
				r = g[i+1]
			}
			ans = max(ans, l+1+r)
		}
	}
	return ans
}
