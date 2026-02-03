package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{-1, 0, 1, 2, -1, -4}
	result := threeSum(nums)
	fmt.Println(result)
}
func threeSum(nums []int) [][]int {
	var result [][]int
	sort.Slice(nums, func(i, j int) bool {
		return nums[j] > nums[i]
	})
	for i:= range nums{

		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		left:= i+1
		right:= len(nums)-1
	
		
		for  left < right{
			sum:= nums[i] + nums[left]+ nums[right]
			if sum >0{
				right --
			}else if sum< 0{
				left ++
			}else{
				array:= []int{nums[i], nums[left],nums[right]}
				result = append(result, array)
				left ++
				right --

				for left < right && nums[left] == nums[left-1] {
					left++
				}

				for left < right && nums[right] == nums[right+1] {
					right--
				}
			}
		}
	}

	return result
}
