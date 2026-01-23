package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{1, 2, 3, 10, 11, 12, 13}
	answer := longestConsecutive(nums)
	fmt.Println(answer)
}

func longestConsecutive(nums []int) int {
	sort.Slice(nums, func(i, j int) bool {
    	return  nums[j] > nums[i]
		})
		sequenceCounter:= 0
		//maxsequence:=0
		nextNum:= 0
		numsequence:= []int{}
		for i:= range nums{
			if sequenceCounter == 0{
				numsequence = append(numsequence,nums[i] )
				sequenceCounter++ 
				nextNum= numsequence[i]+1
			}else{
				if nums[i] ==nextNum{
					numsequence = append(numsequence,nums[i] )
					sequenceCounter++ 
					nextNum++
				}
			}
		}
		return sequenceCounter
	}