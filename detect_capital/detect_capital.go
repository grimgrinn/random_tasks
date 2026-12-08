package main

import (
	"fmt"
	"unicode"
)

// sam
func detectCapitalUse(word string) bool {
	fmt.Println(word)

	upperCount := 0
	firstCapital := false
	otherCapital := false

	for i, s := range word {
		fmt.Println(s)
		if unicode.IsUpper(s) {
			if i == 0 {
				firstCapital = true
			} else {
				otherCapital = true
			}
			upperCount++
		}

	}

	fmt.Println(upperCount)
	if upperCount == len(word) {
		return true
	}

	if otherCapital {
		return false
	}

	if firstCapital {
		return true
	}

	return true
}

// sprosil
// говорит - надо проверять только три условия upperCount == len(word)
// upperCount == 0
// upperCount == 1 и первая буква заглавная
func detectCapitalUse1(word string) bool {
	upperCount := 0
	for _, s := range word {
		if unicode.IsUpper(s) {
			upperCount++
		}
	}

	if upperCount == len(word) {
		return true
	}

	if upperCount == 0 {
		return true
	}

	if upperCount == 1 && unicode.IsUpper(rune(word[0])) {
		return true
	}

	return false
}

func main() {
	str := "sdfdsf"

	fmt.Println(detectCapitalUse1(str))
}
