package main

// Time -> 0(MN) Space -> 0(MN)
func countPyramids(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	f := make([][]int, m)
	for i := range f {
		f[i] = make([]int, n)
	}
	ans := 0

	for i := m - 1; i >= 0; i-- {
		for j := range n {
			if grid[i][j] == 0 {
				f[i][j] = -1
			} else if i == m-1 || j == 0 || j == n-1 {
				f[i][j] = 0
			} else {
				f[i][j] = min(f[i+1][j-1], f[i+1][j], f[i+1][j+1]) + 1
				ans += f[i][j]
			}
		}
	}

	for i := range m {
		for j := range n {
			if grid[i][j] == 0 {
				f[i][j] = -1
			} else if i == 0 || j == 0 || j == n-1 {
				f[i][j] = 0
			} else {
				f[i][j] = min(f[i-1][j-1], f[i-1][j], f[i-1][j+1]) + 1
				ans += f[i][j]
			}
		}
	}

	return ans
}
