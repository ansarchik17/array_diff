package main

import "fmt"

func main() {
	result := ArrayDiff([]int{1, 2, 3}, []int{1, 2})
	fmt.Println(result)
}

func ArrayDiff(a, b []int) []int {
	result := []int{}
	for _, value := range a {
		found := false
		for _, val := range b {
			if value == val {
				found = true
				break
			}
		}
		if !found {
			result = append(result, value)
		}
	}
	return result
}
