package sort

import "errors"

var (
	// ErrCountingRangeTooLarge prevents CountingSort from allocating an excessive array.
	ErrCountingRangeTooLarge = errors.New("counting sort value range is too large")
)
