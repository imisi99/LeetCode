package main

import (
	"fmt"
	"strings"
)

// Time -> 0(N) Space -> 0(1)
func isPrefixString(s string, words []string) bool {
	idx := -1
	n := len(s)
	for i := len(words) - 1; i >= 0; i-- {
		word := len(words[i])
		if word > n {
			continue
		}
		if s[n-word:] == words[i] {
			idx = i
			break
		}
	}

	if idx != -1 {
		builder := &strings.Builder{}
		for i := 0; i <= idx; i++ {
			builder.WriteString(words[i])
		}
		if s == builder.String() {
			return true
		}
	}
	return false
}

// Time -> 0(N) Space -> 0(1)
func isPrefixStringI(s string, words []string) bool {
	pos := 0
	if len(s) < len(words[0]) {
		return false
	}
	for i := range words {
		word := len(words[i])
		if pos+word > len(s) || s[pos:pos+word] != words[i] {
			return false
		}
		pos += word
		if pos >= len(s) {
			return pos == len(s)
		}
	}
	return pos == len(s)
}

func main() {
	fmt.Println(isPrefixString("iloveleetcode", []string{"i", "love", "leetcode", "apples"}))
	fmt.Println(isPrefixString("iloveleetcode", []string{"apples", "i", "love", "leetcode"}))
	fmt.Println(isPrefixStringI("iloveleetcode", []string{"i", "love", "leetcode", "apples"}))
	fmt.Println(isPrefixStringI("iloveleetcode", []string{"apples", "i", "love", "leetcode"}))
}
