package main

import (
	"fmt"
	"strings"
)

// pochti sam ( s contains)
func repeatedStringMatch(a string, b string) int {
	original := a
	counter := 1

	lenab := len(a) + len(b)

	for {
		if strings.Contains(a, b) {
			fmt.Println(a, b, counter)
			fmt.Println("here")
			break
		}

		if counter >= lenab {
			counter = -1
			break
		}

		fmt.Println(a, counter, len(b), len(a), len(b)+len(a))
		a += original
		counter++

	}

	if counter > 0 {
		return counter
	} else {
		return -1
	}
}

// sprosil
func repeatedStringMatch1(a string, b string) int {
	count := (len(a) + len(b) - 1) / len(a)

	s := strings.Repeat(a, count)

	if strings.Contains(s, b) {
		return count
	}

	s += a

	if strings.Contains(s, b) {
		return count + 1
	}

	return -1
}

func main() {
	a := "abc"
	b := "cabcabca"

	fmt.Println(repeatedStringMatch(a, b))
	fmt.Println(repeatedStringMatch1(a, b))
}
