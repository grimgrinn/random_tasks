package main

import (
	"fmt"
	"strings"
)

func licenseKeyFormatting(s string, k int) string {
	new := strings.ToUpper(strings.ReplaceAll(s, "-", ""))

	leng := len(new)
	if leng == 0 {
		return ""
	}

	var result []byte
	count := 0

	for i := leng - 1; i >= 0; i-- {
		result = append(result, new[i])
		count++

		if count == k && i != 0 {
			result = append(result, '-')
			count = 0
		}
	}

	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}

func main() {
	str := "5F3Z-2e-9-w"
	k := 4

	fmt.Println(licenseKeyFormatting(str, k))
}
