package main

import "fmt"

// Time -> 0(N) Space -> 0(1)
func minimumBuckets(hamsters string) int {
	lastFood := -2
	minFood := 0
	for i := range hamsters {
		if hamsters[i] == 'H' {
			if i-1 == lastFood {
				continue
			} else if i < len(hamsters)-1 && hamsters[i+1] != 'H' {
				lastFood = i + 1
				minFood++
			} else if i > 0 && hamsters[i-1] != 'H' {
				lastFood = i - 1
				minFood++
			} else {
				return -1
			}
		}
	}

	return minFood
}

func main() {
	fmt.Println(minimumBuckets("H..H"))
	fmt.Println(minimumBuckets(".H.H."))
	fmt.Println(minimumBuckets(".HHH."))
}
