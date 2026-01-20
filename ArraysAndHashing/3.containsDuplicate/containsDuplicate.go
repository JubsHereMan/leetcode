/*  

Contains Duplicate


Given an integer array nums, return true if any value appears more than once in the array,
otherwise return false.

Example 1:

Input: nums = [1, 2, 3, 3]

Output: true

Example 2:

Input: nums = [1, 2, 3, 4]

Output: false


*/

package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 3}
	result := hasDuplicate(nums)
	fmt.Println(result)

}

func hasDuplicate(nums []int) bool {
	reckon:= map[int]int{}
	for i:= range nums{
		_,ok:= reckon[nums[i]]
		if ok{
			reckon[nums[i]]++
			return true
		}else{
			reckon[nums[i]] = 1
		}
		} 
return false
}
