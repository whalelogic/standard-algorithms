// Package search implements searching and graph traversal algorithms.
package search

// LinearSearch returns the index of target in arr, or -1 if it is absent.
func LinearSearch(arr []int, target int) int {
	for i, v := range arr {
		if v == target {
			return i
		}
	}
	return -1
}

// LinearSearchString returns the index of target in arr, or -1 if it is absent.
func LinearSearchString(arr []string, target string) int {
	for i, v := range arr {
		if v == target {
			return i
		}
	}
	return -1
}
