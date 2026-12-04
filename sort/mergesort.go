package sort

// Merge combines two sorted slices into a new sorted slice.
func Merge(left, right []int) []int {
	result := []int{}
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)

	return result
}

func MergeSort(list []int) []int {
	if len(list) <= 1 {
		return list
	}

	mid := len(list) / 2
	left := list[:mid]
	right := list[mid:]
	left = MergeSort(left)
	right = MergeSort(right)
	return Merge(left, right)
}
