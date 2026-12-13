package main

import (
	"fmt"
	"strings"
)

// Time -> 0(N) Space -> 0(1)
func replaceDigits(s string) string {
	array := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z"}
	cache := make(map[string]int, 0)
	for idx := range array {
		cache[array[idx]] = idx
	}

	result := strings.Builder{}
	for i := range s {
		if i%2 != 0 {
			v := cache[string(s[i-1])]
			v += int(s[i] - '0')
			char := array[v]
			result.WriteString(char)
		} else {
			result.WriteByte(s[i])
		}
	}

	return result.String()
}

func main() {
	fmt.Println(replaceDigits("a1c1e1"))
	fmt.Println(replaceDigits("a1b2c3d4e"))
}
