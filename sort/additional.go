package sort

import "strconv"

// InsertionSort sorts list in place and returns it.
func InsertionSort(list []int) []int {
	for i := 1; i < len(list); i++ {
		value := list[i]
		j := i
		for j > 0 && list[j-1] > value {
			list[j] = list[j-1]
			j--
		}
		list[j] = value
	}
	return list
}

// SelectionSort sorts list in place and returns it.
func SelectionSort(list []int) []int {
	for i := range list {
		minimum := i
		for j := i + 1; j < len(list); j++ {
			if list[j] < list[minimum] {
				minimum = j
			}
		}
		list[i], list[minimum] = list[minimum], list[i]
	}
	return list
}

// HeapSort sorts list in place and returns it.
func HeapSort(list []int) []int {
	n := len(list)
	var siftDown func(int, int)
	siftDown = func(root, end int) {
		for {
			child := root*2 + 1
			if child >= end {
				return
			}
			if child+1 < end && list[child] < list[child+1] {
				child++
			}
			if list[root] >= list[child] {
				return
			}
			list[root], list[child] = list[child], list[root]
			root = child
		}
	}
	for i := n/2 - 1; i >= 0; i-- {
		siftDown(i, n)
	}
	for end := n - 1; end > 0; end-- {
		list[0], list[end] = list[end], list[0]
		siftDown(0, end)
	}
	return list
}

// RadixSort sorts integers in place and returns them.
func RadixSort(list []int) []int {
	const radix = 256
	signMask := uint(1) << (strconv.IntSize - 1)
	for shift := 0; shift < strconv.IntSize; shift += 8 {
		counts := [radix]int{}
		output := make([]int, len(list))
		for _, value := range list {
			key := uint(value) ^ signMask
			counts[byte(key>>shift)]++
		}
		for i := 1; i < len(counts); i++ {
			counts[i] += counts[i-1]
		}
		for i := len(list) - 1; i >= 0; i-- {
			key := uint(list[i]) ^ signMask
			digit := byte(key >> shift)
			counts[digit]--
			output[counts[digit]] = list[i]
		}
		copy(list, output)
	}
	return list
}

// CountingSort sorts integers in place and returns an error when the value
// range would require an excessive count array.
func CountingSort(list []int) ([]int, error) {
	if len(list) == 0 {
		return list, nil
	}
	minimum, maximum := list[0], list[0]
	for _, value := range list[1:] {
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	const maxCountingRange = 1 << 24
	if uint64(maximum)-uint64(minimum) >= maxCountingRange {
		return nil, ErrCountingRangeTooLarge
	}
	counts := make([]int, int(int64(maximum)-int64(minimum)+1))
	for _, value := range list {
		counts[value-minimum]++
	}
	next := 0
	for offset, count := range counts {
		for ; count > 0; count-- {
			list[next] = minimum + offset
			next++
		}
	}
	return list, nil
}

// ShellSort sorts list in place and returns it.
func ShellSort(list []int) []int {
	for gap := len(list) / 2; gap > 0; gap /= 2 {
		for i := gap; i < len(list); i++ {
			value, j := list[i], i
			for j >= gap && list[j-gap] > value {
				list[j] = list[j-gap]
				j -= gap
			}
			list[j] = value
		}
	}
	return list
}

// BucketSort sorts integers in place and returns them.
func BucketSort(list []int) []int {
	if len(list) < 2 {
		return list
	}
	minimum, maximum := list[0], list[0]
	for _, value := range list[1:] {
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	bucketCount := len(list)
	buckets := make([][]int, bucketCount)
	rangeSize := float64(maximum) - float64(minimum)
	for _, value := range list {
		index := 0
		if rangeSize > 0 {
			index = int((float64(value) - float64(minimum)) / rangeSize * float64(bucketCount))
		}
		if index >= bucketCount {
			index = bucketCount - 1
		}
		buckets[index] = append(buckets[index], value)
	}
	next := 0
	for _, bucket := range buckets {
		InsertionSort(bucket)
		copy(list[next:], bucket)
		next += len(bucket)
	}
	return list
}
