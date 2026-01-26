package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	Input := "Was it a car or a cat I saw?"
	output := isPalindrome(Input)
	fmt.Println(output)
}

func isPalindrome(s string) bool {
	s = strings.ToLower(s)
	var chars []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			chars = append(chars, r)
		}
	}

	i, j := 0, len(chars)-1
	for i < j {
		if chars[i] != chars[j] {
			return false
		}
		i++
		j--
	}
	return true
}