package main

import (
	"fmt"
)

// sam
func rotateString(s string, goal string) bool {
	fmt.Println(s, len(s))
	fmt.Println(goal)

	res1 := []rune(s)
	res2 := []rune(goal)
	lens := len(s)

	for i := 0; i < len(s); i++ {
		fmt.Println(string(res1[i]), i)
	}

	fmt.Println("   ")

	for i := 0; i < lens; i++ {

		// if reflect.DeepEqual(res1, res2) {
		// 	return true
		// }

		if string(res1) == string(res2) {
			return true
		}

		top := res1[0]
		end := res1[len(res1)-1]

		fmt.Println(string(res1))
		fmt.Println(string(res1), string(top), string(end), i, "...")

		res1 = res1[1:]
		res1 = append(res1, top)

	}

	return false

}

// sprosil
func rotateString1(s string, goal string) bool {
	if len(s) != len(goal) {
		return false
	}

	if s == goal {
		return true
	}

	res1 := []rune(s)
	res2 := []rune(goal)

	for i := 0; i < len(s)-1; i++ {
		top := res1[0]
		res1 = append(res1[1:], top)
		if string(res1) == string(res2) {
			return true
		}
	}
	return false
}

func main() {
	str := "abcde"
	goal := "cdeab"

	fmt.Println(rotateString(str, goal))
	fmt.Println(rotateString1(str, goal))
}
