package main

import (
	"fmt"
)

func main() {
	nums := []int{3,4,5,6}
	target := 7
	result:= []int{}
	result = twoSum(nums, target)
	fmt.Println(result)
}

func twoSum(nums []int, target int) []int {
    search:= map[int]int{}
		result :=[]int{}
    for i:= range nums{
		count:= target - nums[i]
		index, ok:= search[count] 
		if ok {
			result = append(result, index, i)
			break
		}
        search[nums[i]] = i
    }


	return result
}
