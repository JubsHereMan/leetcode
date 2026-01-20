
/* 
Two Sum
Given an array of integers nums and an integer target, 
return the indices i and j such that nums[i] + nums[j] == target and i != j.
You may assume that every input has exactly one pair of indices i and j that satisfy the condition.
Return the answer with the smaller index first.

Example 1:
Input: 
nums = [3,4,5,6], target = 7

Output: [0,1]
Explanation: nums[0] + nums[1] == 7, so we return [0, 1].

Example 2:

Input: nums = [4,5,6], target = 10

Output: [0,2]
 */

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
