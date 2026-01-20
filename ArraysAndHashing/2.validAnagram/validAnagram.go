/* 
Valid Anagram

Given two strings s and t, return true if the two strings are anagrams of each other, 
otherwise return false.
An anagram is a string that contains the exact same characters as another string,
 but the order of the characters can be different.

Example 1:

Input: s = "racecar", t = "carrace"

Output: true
Example 2:

Input: s = "jar", t = "jam"

Output: false
*/

package main

import (
	"fmt"
)

func main() {
	s := "racecar"
	t := "carrace"
	result := isAnagram(s, t)
	fmt.Println(result)
}

func isAnagram(s string, t string) bool {
sr:= []rune(s)
st:= []rune(t)

if len(sr) != len(st){
	return false
}

appear:= map[rune]int{}
for i := range sr{
	 _, ok := appear[sr[i]]
	 if ok{
		appear[sr[i]]++
	}else{
	appear[sr[i]] = 1
	}
}

for i:= range st{
	_,ok1 := appear[st[i]]
	if ok1{
		appear[st[i]]--
	}else{
		return  false
	}

	if appear[st[i]] <0{
		return  false
	}
}

fmt.Println(appear)
return true
}
