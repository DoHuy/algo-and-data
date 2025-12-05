package main

import (
	core_logic "algo-and-data/core"
	"fmt"
)

func main() {
	fmt.Println("Gray Code, n = 2: ", core_logic.GrayCode(2))
	fmt.Println("Sum of Distances in Tree, n = 6, edges = [][]int{{0, 1}, {0, 2}, {2, 3}, {2, 4}, {2, 5}} \nOutput: ", core_logic.SumOfDistancesInTree(6, [][]int{{0, 1}, {0, 2}, {2, 3}, {2, 4}, {2, 5}}))

	fmt.Println("Find Length of Maximum Length Subarray")
	nums1 := []int{1, 2, 3, 2, 1}
	nums2 := []int{3, 2, 1, 4, 7}
	fmt.Printf("Output 3 is expected: %d\n", core_logic.FindLength(nums1, nums2))
}
