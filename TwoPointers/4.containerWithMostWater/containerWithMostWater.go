package main

import "fmt"

func main() {
	heights := []int{1,7,2,5,4,7,3,6}
	result := maxArea(heights)
	fmt.Println(result)
}

func maxArea(heights []int) int {
	maxVolume:= 0
	var times int
	i,j := 0, len(heights)-1
		for i < j{
			distance:= j - i
				if heights[i] < heights[j]{
				times= distance * heights[i]
				}else{
				times= distance * heights[j]
				}
				if times > maxVolume{
				maxVolume = times
				}
			if heights[i] < heights[j]{
				i++
			}else{
				j--
			}
	}

	return maxVolume
}
