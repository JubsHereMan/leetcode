package main

import (
	"fmt"
	"strings"
)

func main() {
	Input := "Was it a car or a cat I saw?"
	output := isPalindrome(Input)
	fmt.Println(output)
}

func isPalindrome(s string) bool {
 	remove:= []string{"?","!",",","."," ","'",":"}
	s= strings.ToLower(s)
	for _,r:= range remove{
		s = strings.ReplaceAll(s,r,"")
	}
	sr:= []rune(s)
	
	var r []rune
	
	for i:= len(sr)-1; i >= 0; i--{
		r= append (r, sr[i])
	}
	
	tostr:= string(r)
	if s != tostr{
		return false
	}
	return true
}
