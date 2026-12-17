package main

import (
	"fmt"
	"strings"
	"unicode"
)

// sam
func maskPII(s string) string {
	fmt.Println(s)

	var res []byte

	if strings.Contains(s, "@") {
		fmt.Println("email")
		s = strings.ToLower(s)
		fmt.Println(s)

		res = append(res, s[0])
		res = append(res, []byte{42, 42, 42, 42, 42}...)
		fmt.Println("res ->", res)

		atindex := 0

		for i := 0; i < len(s)-1; i++ {
			if s[i+1] == 64 {
				res = append(res, byte(s[i]))
				atindex = i + 1
			}
		}

		for i := atindex; i < len(s); i++ {
			res = append(res, s[i])
		}
	} else {
		fmt.Println("phone")

		codenumbers := 0

		if s[0] == 43 {
			fmt.Println("plus")

			for i := 1; i < len(s); i++ {
				if !unicode.IsDigit(rune(s[i])) {
					break
				}
				codenumbers++

			}

			res = append(res, 43)

			for i := 0; i < codenumbers; i++ {
				res = append(res, 42)
			}

			res = append(res, 45, 42, 42, 42, 45, 42, 42, 42, 45)

			for j := len(s) - 4; j < len(s); j++ {
				res = append(res, s[j])
			}
		}
	}

	return string(res)
}

// sprosil
func maskPII1(s string) string {
	if strings.Contains(s, "@") {
		s = strings.ToLower(s)
		at := strings.Index(s, "@")
		name := s[:at]
		domain := s[at+1:]
		return string(name[0]) + "*****" + string(name[len(name)-1]) + "@" + domain
	}

	var digits []byte
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			digits = append(digits, s[i])
		}
	}

	n := len(digits)

	last4 := string(digits[n-4:])

	if n == 10 {
		return "***-***-" + last4
	}

	coutryLen := n - 10
	countyStarts := strings.Repeat("*", coutryLen)
	return "+" + countyStarts + "-***-***-" + last4
}

func main() {

	s := "LeetCode@LeetCode.com"
	s1 := "1(234)567-890"
	s2 := "+14-234-567-8901"

	fmt.Println("s", maskPII(s))
	fmt.Println("s1 ", maskPII(s1))
	fmt.Println("s2 ", maskPII(s2))

	fmt.Println(maskPII1(s))
	fmt.Println(maskPII1(s1))
	fmt.Println(maskPII1(s2))

}
