/* 
Group Anagrams


Given an array of strings strs, group all anagrams together into sublists.
 You may return the output in any order.
An anagram is a string that contains the exact same characters as another string,
 but the order of the characters can be different.

Example 1:

Input: strs = ["act","pots","tops","cat","stop","hat"]

Output: [["hat"],["act", "cat"],["stop", "pots", "tops"]]
Example 2:

Input: strs = ["x"]

Output: [["x"]]
Example 3:

Input: strs = [""]

Output: [[""]]


*/

package main

import (
	"fmt"
	"sort"
)

func main() {
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	result := groupAnagrams(strs)
	fmt.Println(result)

}

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)

	for _, word := range strs {
		r := []rune(word)
		sort.Slice(r, func(i, j int) bool {
			return r[i] < r[j]
		})

		key := string(r)
		groups[key] = append(groups[key], word)
		fmt.Println(groups)
	}

	output := [][]string{}
	for _, group := range groups {
		output = append(output, group)
	}

	return output
}
