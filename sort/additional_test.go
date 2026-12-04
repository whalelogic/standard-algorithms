package sort

import (
	"slices"
	"testing"
)

func TestAllSorts(t *testing.T) {
	tests := []struct {
		name string
		sort func([]int) []int
	}{
		{"bubble", BubbleSort},
		{"quick", QuickSort},
		{"merge", MergeSort},
		{"insertion", InsertionSort},
		{"selection", SelectionSort},
		{"heap", HeapSort},
		{"shell", ShellSort},
		{"bucket", BucketSort},
		{"counting", func(values []int) []int {
			sorted, err := CountingSort(values)
			if err != nil {
				t.Fatal(err)
			}
			return sorted
		}},
		{"radix", RadixSort},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.sort([]int{0, -4, 8, 3, -4, 1})
			if !slices.Equal(got, []int{-4, -4, 0, 1, 3, 8}) {
				t.Fatalf("sort() = %v", got)
			}
		})
	}
	maximum := int(^uint(0) >> 1)
	minimum := -maximum - 1
	if got := RadixSort([]int{maximum, 0, minimum, -1}); !slices.Equal(got, []int{minimum, -1, 0, maximum}) {
		t.Fatalf("RadixSort() with integer limits = %v", got)
	}
}
