package main

import (
	"fmt"
	"slices"
)

func matchReplacement(s, sub string, mappings [][]byte) bool {
	cache := make(map[byte][]byte, 0)
	for maps := range mappings {
		old, new := mappings[maps][0], mappings[maps][1]
		prev := cache[old]
		prev = append(prev, new)
		cache[old] = prev
	}

	for st := 0; st+len(sub) <= len(s); st++ {
		idx := st
		j := 0
		for j < len(sub) {
			if s[idx] != sub[j] {
				v, exist := cache[sub[j]]
				if !exist || !slices.Contains(v, s[idx]) {
					break
				}
			}
			j++
			idx++
			if j == len(sub) {
				return true
			}
		}
	}
	return false
}

func main() {
	fmt.Println(matchReplacement("fooleetbar", "f001", [][]byte{{'o', '0'}}))
	fmt.Println(matchReplacement("fool3e7bar", "leet", [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}}))
}
