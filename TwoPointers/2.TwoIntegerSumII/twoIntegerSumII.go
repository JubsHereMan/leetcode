package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4}
	target := 3
	result := twoSum(numbers, target)
	fmt.Println(result)

}

func twoSum(numbers []int, target int) []int {
	result := []int{}

	i,j := 0, len(numbers)-1
	for i < j{
		numA:=numbers[i]  
		numB:= numbers[j]
		sum := numA + numB
		if sum > target{
			j--
		}

		if sum < target{
			i++
		}
		if sum ==target{
			result = append(result, i+1,j+1)
			return  result
		}
	
	}

	return result
}

