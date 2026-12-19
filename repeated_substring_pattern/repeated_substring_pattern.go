package main

import "fmt"

// sam
func repeatedSubstringPattern(s string) bool {
	fmt.Println(s)

	if len(s) == 1 {
		return true
	}

	if len(s) == 2 && s[0] == s[1] {
		return true
	}

	if len(s)%2 != 0 {
		return false
	}

	divider := 0

	for i := 1; i < len(s); i++ {
		fmt.Println("here")

		fmt.Println(s[:divider], s[len(s)-divider:], i, len(s)%i)
		if len(s)%i == 0 {
			divider = i

			if s[:divider] == s[len(s)-divider:] {
				fmt.Println("divider -> ", divider)
				fmt.Println("s[:divider] -> ", s[:divider])
				fmt.Println("s[len(s)-divider:] -> ", s[len(s)-divider:])
				return true
			}
		}
	}

	// fmt.Println(s[:divider], s[len(s)-divider:], divider)

	// for i, j := divider, len(s)-divider; i <= len(s)/2; i, j = i+1, j-1 {
	// 	fmt.Println(i, j)

	// 	fmt.Printf("ttt %v, %v\n", s[:i], s[j:])
	// 	if s[:i] == s[j:] {
	// 		fmt.Println("trtr")
	// 		return true
	// 	}
	// }

	// fmt.Println(len(s))

	// fmt.Println(s[:len(s)/2])
	// fmt.Println(s[len(s)/2:])

	// if s[:len(s)/2] == s[len(s)/2:] {
	// 	return true
	// }

	return false
}

// sprosil -_-
func repeatedSubstringPattern1(s string) bool {
	fmt.Println(s)
	for p := 1; p <= len(s)/2; p++ {
		if len(s)%p != 0 {
			continue
		}

		ok := true
		for i := p; i < len(s); i++ {
			fmt.Println(i, string(s[i]), i%p, string(s[i%p]))
			if s[i] != s[i%p] {
				ok = false
				fmt.Println("-------")
				break
			}
		}

		if ok {
			return true
		}
	}
	return false
}

func main() {

	// str := "abab"
	// str1 := "aba"
	str2 := "ababba"
	// str3 := "aa"

	// fmt.Println(repeatedSubstringPattern(str))
	// fmt.Println(repeatedSubstringPattern(str1))
	fmt.Println(repeatedSubstringPattern1(str2))
	// fmt.Println(repeatedSubstringPattern(str3))
}
