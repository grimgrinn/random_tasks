package main

import "fmt"

// sam
func twoSum(nums []int, target int) []int {
	fmt.Println(nums, target)

	for i := 0; i < len(nums); i++ {
		for j := 0; j < len(nums); j++ {
			if nums[i]+nums[j] == target && i != j {
				return []int{i, j}
			}
		}
	}

	return []int{}
}

// sprosil
func twoSum1(nums []int, target int) []int {
	seen := make(map[int]int)

	for i, num := range nums {
		needed := target - num
		if j, ok := seen[needed]; ok {
			return []int{i, j}
		}

		seen[num] = i
	}

	return []int{}
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9

	fmt.Println(twoSum(nums, target))
	fmt.Println(twoSum1(nums, target))
}
