package main

import (
	"fmt"
)

func main() {
	nums := []int{1, 2, 3, 10, 11, 12, 13}
	answer := longestConsecutive(nums)
	fmt.Println(answer)
}

func longestConsecutive(nums []int) int {
	if len(nums) == 0{
		return 0
	}

	set := make(map[int]bool)
	for _,n:= range nums{
		set[n]=true
	}
	longest:= 0
	for n:= range set{
		if !set[n-1]{
			streak:=1
			curr:= n
			for set [curr+1]{
				curr++
				streak++
			}
			if streak > longest{
				longest= streak
			}
		}
	}
	return longest
	}