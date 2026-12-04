package arrays

import "iter"

// Backward returns an iterator over items from the last index to the first.
func Backward[T any](items []T) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := len(items) - 1; i >= 0; i-- {
			if !yield(i, items[i]) {
				return
			}
		}
	}
}

// Countdown returns an iterator over integers from start down to zero.
func Countdown(start int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; i >= 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}
