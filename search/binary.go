package search

// BinarySearch returns the index of target in a sorted slice, or -1 if absent.
func BinarySearch(values []int, target int) int {
	low, high := 0, len(values)-1
	for low <= high {
		mid := low + (high-low)/2
		switch {
		case values[mid] < target:
			low = mid + 1
		case values[mid] > target:
			high = mid - 1
		default:
			return mid
		}
	}
	return -1
}
