package main

import "fmt"

func isPossible(target []int) bool {
	for {
		max := 0
		maxi := 0
		sum := 0

		for i := 0; i < len(target); i++ {
			sum += target[i]
		}

		for i := 0; i < len(target); i++ {
			if max < target[i] {
				max = target[i]
				maxi = i
			}
		}

		if max == 1 {
			return true
		}

		rest := sum - max

		if rest == 0 {
			return false
		}

		prev := max % rest

		if prev == 0 {
			prev = rest
		}

		if prev < 1 || prev >= max {
			return false
		}

		target[maxi] = prev

	}
}

func main() {
	target := []int{9, 3, 5}

	fmt.Println(isPossible(target))
}
