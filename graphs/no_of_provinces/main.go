/*
Number of Provinces

Problem:
	There are n cities. isConnected is an n x n matrix where
		isConnected[i][j] = 1  -> city i and city j are directly connected
		isConnected[i][j] = 0  -> they are not
	A province is a group of cities connected directly or through other cities.
	Return the number of provinces.

Important: this is an ADJACENCY MATRIX, not a grid.
	- Each ROW i is a city (a node).
	- Row i lists the neighbours of city i: every j where isConnected[i][j] == 1.
	- We do NOT move up/down/left/right like in Number of Islands.
	  From city i we jump to any city j that row i says is connected.

Idea:
	- This is "count connected components" in a graph.
	- Loop over every city. If it is not visited, it starts a NEW province:
	  count++, then run DFS from it.
	- DFS visits every city reachable from it and marks them visited,
	  so the rest of that province is never counted again.
	- Final count = number of times we started a DFS.
	(Same pattern as Number of Islands, only the "neighbours" are different.)

Time:  O(n^2)  - for each city we scan its whole row once.
Space: O(n)    - visited array + recursion stack.
*/

package main

import "fmt"

/*
dfs marks every city reachable from city as visited.

Input:
	isConnected - the n x n adjacency matrix
	visited     - visited[c] is true if city c is already explored
	city        - the current city (row index)

How it works:
	1. Mark city as visited.
	2. Scan its row: for every j with isConnected[city][j] == 1
	   that is not visited yet, call dfs(j) (go deeper).
	3. When no new neighbour is left, return back to the previous city.

Note: visited is a plain slice, not a pointer. dfs only changes its
elements, which are shared with the caller, so numProvinces sees the updates.
*/
func dfs(isConnected [][]int, visited []bool, city int) {
	visited[city] = true

	for j := range len(isConnected) {
		if isConnected[city][j] == 1 && !visited[j] {
			dfs(isConnected, visited, j)
		}
	}
}

/*
noOfProvinces returns the number of provinces (connected groups of cities).

Input:
	isConnected - n x n matrix, 1 = cities i and j connected, 0 = not

How it works:
	1. Create a visited array of size n (one entry per CITY, not per cell).
	2. Loop over every city i.
	3. If city i is not visited, a new province is found:
	   count++ and call dfs to mark the whole province as visited.
	4. Return count.
*/
func noOfProvinces(isConnected [][]int) int {
	n := len(isConnected)
	visited := make([]bool, n)

	count := 0

	for i := range n {
		if !visited[i] {
			count++
			dfs(isConnected, visited, i)
		}
	}

	return count
}

/*
main runs noOfProvinces on sample inputs.

Example 1:
	1 1 0
	1 1 0
	0 0 1
	Cities 0-1 are connected, city 2 is alone.
	Provinces: {0, 1}, {2}
	Expected output: 2

Example 2:
	1 0 0 1
	0 1 1 0
	0 1 1 1
	1 0 1 1
	Edges: 0-3, 1-2, 2-3  ->  0 - 3 - 2 - 1 are all linked.
	Provinces: {0, 1, 2, 3}
	Expected output: 1
	(Treating this as a grid of islands would wrongly give 4.)

Example 3:
	1 0 0
	0 1 0
	0 0 1
	No city is connected to another.
	Expected output: 3
*/
func main() {
	fmt.Println("Number of provinces: ", noOfProvinces([][]int{
		{1, 1, 0},
		{1, 1, 0},
		{0, 0, 1},
	}))

	fmt.Println("Number of provinces: ", noOfProvinces([][]int{
		{1, 0, 0, 1},
		{0, 1, 1, 0},
		{0, 1, 1, 1},
		{1, 0, 1, 1},
	}))

	fmt.Println("Number of provinces: ", noOfProvinces([][]int{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}))
}
