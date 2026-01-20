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
