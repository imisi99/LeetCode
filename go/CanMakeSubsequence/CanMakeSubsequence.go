package main

import "fmt"

func canMakeSubsequence(s, t string) bool {
	n, m := len(s), len(t)
	if n > m {
		return false
	}

	pre := make([]int, n+1)
	for i := range pre {
		pre[i] = m + 1
	}
	pre[0] = 0
	j := 0
	for i := range n {
		for j < m && t[j] != s[i] {
			j++
		}
		if j == m {
			break
		}
		j++
		pre[i+1] = j
	}

	suf := make([]int, n+1)
	for i := range suf {
		suf[i] = -1
	}
	suf[n] = m
	j = m - 1
	for i := n - 1; i >= 0; i-- {
		for j >= 0 && t[j] != s[i] {
			j--
		}
		if j < 0 {
			break
		}
		suf[i] = j
		j--
	}

	for i := range n {
		if pre[i] < suf[i+1] {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(canMakeSubsequence("cat", "chat"))
	fmt.Println(canMakeSubsequence("plane", "apple"))
}
