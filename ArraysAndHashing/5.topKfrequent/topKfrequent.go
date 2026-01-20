package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{1, 2, 2, 3, 3, 3}
	k := 2
	answer := topKFrequent(nums, k)
	fmt.Println(answer)
}

func topKFrequent(nums []int, k int) []int {
	frequency:= map[int]int{}
	answer:= []int{}
	for i:= range nums{
		_,ok := frequency[nums[i]]
		if ok{
			frequency[nums[i]]++
		}else{
			frequency[nums[i]] = 1
		}
	}

	type pair struct{
		num int 
		freq int
	}
	sliceNum := []pair{}

	for num, freq := range frequency{
		sliceNum = append(sliceNum, pair{
			num: num,
			freq: freq,
		})

	}
	sort.Slice(sliceNum, func(i, j int) bool {
    	return  sliceNum[j].freq < sliceNum[i].freq
		})
	fmt.Println(sliceNum)

	for i := 0; i < k; i++{
		answer = append(answer, sliceNum[i].num)
	}
	return answer
}
