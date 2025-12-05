package core_logic

/*
Gray Code

An n-bit gray code sequence is a sequence of 2^n integers where:

Every integer is in the inclusive range [0, 2^n - 1],
The first integer is 0,
An integer appears no more than once in the sequence,
The binary representation of every pair of adjacent integers differs by exactly one bit, and
The binary representation of the first and last integers differs by exactly one bit.
Given an integer n, return any valid n-bit gray code sequence.
*/

func GrayCode(n int) []int {
	length := 1 << n
	data := make([]int, length)

	for i := range length {
		data[i] = i ^ (i >> 1)
	}

	return data

}

/*
Sum of Distances in Tree
There is an undirected connected tree with n nodes labeled from 0 to n - 1 and n - 1 edges.
You are given the integer n and the array edges where edges[i] = [ai, bi] indicates that there is an edge between nodes ai and bi in the tree.
Return an array answer of length n where answer[i] is the sum of the distances between the ith node in the tree and all other nodes.
*/

func SumOfDistancesInTree(n int, edges [][]int) []int {
	graph := make([][]int, n)
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	count := make([]int, n)
	ans := make([]int, n)

	var dfs1 func(node, parent int)
	dfs1 = func(node, parent int) {
		count[node] = 1
		for _, child := range graph[node] {
			if child != parent {
				dfs1(child, node)
				count[node] += count[child]
				ans[node] += ans[child] + count[child]
			}
		}
	}

	var dfs2 func(node, parent int)
	dfs2 = func(node, parent int) {
		for _, child := range graph[node] {
			if child != parent {

				ans[child] = ans[node] - count[child] + (n - count[child])

				dfs2(child, node)
			}
		}
	}

	dfs1(0, -1)
	dfs2(0, -1)

	return ans
}

/*
Maximum Length of Repeated Subarray

Given two integer arrays nums1 and nums2, return the maximum length of a subarray that appears in both arrays.
*/

func FindLength(arr1 []int, arr2 []int) int {
	n := len(arr1)
	m := len(arr2)

	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}

	maxLen := 0

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if arr1[i-1] == arr2[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1

				if dp[i][j] > maxLen {
					maxLen = dp[i][j]
				}
			}
		}
	}

	return maxLen
}
