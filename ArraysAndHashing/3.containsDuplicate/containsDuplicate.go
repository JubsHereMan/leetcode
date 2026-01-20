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
