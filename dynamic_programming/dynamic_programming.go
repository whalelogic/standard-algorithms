// Package dynamic_programming provides classic dynamic programming algorithms.
package dynamic_programming

import (
	"errors"
	"math"
)

var (
	ErrInvalidInput  = errors.New("invalid input")
	ErrTooManyCities = errors.New("traveling salesman supports at most 20 cities")
)

// Fibonacci returns the nth Fibonacci number, with F(0)=0 and F(1)=1.
func Fibonacci(n int) (int, error) {
	if n < 0 {
		return 0, ErrInvalidInput
	}
	if n < 2 {
		return n, nil
	}
	previous, current := 0, 1
	for i := 2; i <= n; i++ {
		previous, current = current, previous+current
	}
	return current, nil
}

// Knapsack returns the maximum value of a 0/1 knapsack.
func Knapsack(weights, values []int, capacity int) (int, error) {
	if len(weights) != len(values) || capacity < 0 {
		return 0, ErrInvalidInput
	}
	best := make([]int, capacity+1)
	for i, weight := range weights {
		if weight < 0 || values[i] < 0 {
			return 0, ErrInvalidInput
		}
		for current := capacity; current >= weight; current-- {
			if candidate := best[current-weight] + values[i]; candidate > best[current] {
				best[current] = candidate
			}
		}
	}
	return best[capacity], nil
}

// LongestCommonSubsequence returns the length of the longest common
// subsequence of a and b.
func LongestCommonSubsequence(a, b string) int {
	previous, current := make([]int, len(b)+1), make([]int, len(b)+1)
	for _, left := range a {
		for j, right := range b {
			if left == right {
				current[j+1] = previous[j] + 1
			} else if current[j] > previous[j+1] {
				current[j+1] = current[j]
			} else {
				current[j+1] = previous[j+1]
			}
		}
		previous, current = current, previous
		clear(current)
	}
	return previous[len(b)]
}

// MinCoins returns the fewest coins needed to make amount.
func MinCoins(coins []int, amount int) (int, bool, error) {
	if amount < 0 {
		return 0, false, ErrInvalidInput
	}
	for _, coin := range coins {
		if coin <= 0 {
			return 0, false, ErrInvalidInput
		}
	}
	best := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		best[i] = math.MaxInt
		for _, coin := range coins {
			if coin <= i && best[i-coin] != math.MaxInt && best[i-coin]+1 < best[i] {
				best[i] = best[i-coin] + 1
			}
		}
	}
	if best[amount] == math.MaxInt {
		return 0, false, nil
	}
	return best[amount], true, nil
}

// MatrixChainMultiplication returns the minimum scalar multiplication count.
// dimensions describes matrices with sizes dimensions[i] x dimensions[i+1].
func MatrixChainMultiplication(dimensions []int) (int, error) {
	if len(dimensions) < 2 {
		return 0, ErrInvalidInput
	}
	for _, dimension := range dimensions {
		if dimension <= 0 {
			return 0, ErrInvalidInput
		}
	}
	n := len(dimensions) - 1
	cost := make([][]int, n)
	for i := range cost {
		cost[i] = make([]int, n)
	}
	for length := 2; length <= n; length++ {
		for i := 0; i+length <= n; i++ {
			j := i + length - 1
			cost[i][j] = math.MaxInt
			for k := i; k < j; k++ {
				candidate := cost[i][k] + cost[k+1][j] + dimensions[i]*dimensions[k+1]*dimensions[j+1]
				if candidate < cost[i][j] {
					cost[i][j] = candidate
				}
			}
		}
	}
	return cost[0][n-1], nil
}

// EditDistance returns the Levenshtein distance between a and b.
func EditDistance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	previous := make([]int, len(br)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, left := range ar {
		current := make([]int, len(br)+1)
		current[0] = i + 1
		for j, right := range br {
			cost := 1
			if left == right {
				cost = 0
			}
			current[j+1] = min(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return previous[len(br)]
}

// RodCutting returns the best revenue for a rod of length. prices[i] is the
// price of a piece of length i+1.
func RodCutting(prices []int, length int) (int, error) {
	if length < 0 || length > len(prices) {
		return 0, ErrInvalidInput
	}
	best := make([]int, length+1)
	for size := 1; size <= length; size++ {
		for piece := 1; piece <= size; piece++ {
			if revenue := prices[piece-1] + best[size-piece]; revenue > best[size] {
				best[size] = revenue
			}
		}
	}
	return best[length], nil
}

// CanPartition reports whether values can be split into two subsets with equal sums.
func CanPartition(values []int) (bool, error) {
	total := 0
	for _, value := range values {
		if value < 0 {
			return false, ErrInvalidInput
		}
		total += value
	}
	if total%2 != 0 {
		return false, nil
	}
	target := total / 2
	reachable := make([]bool, target+1)
	reachable[0] = true
	for _, value := range values {
		for sum := target; sum >= value; sum-- {
			reachable[sum] = reachable[sum] || reachable[sum-value]
		}
	}
	return reachable[target], nil
}

// TravelingSalesman returns the minimum tour cost beginning and ending at city
// zero. The cost matrix must be square and have at most 20 cities.
func TravelingSalesman(costs [][]int) (int, error) {
	n := len(costs)
	if n == 0 {
		return 0, nil
	}
	if n > 20 {
		return 0, ErrTooManyCities
	}
	for _, row := range costs {
		if len(row) != n {
			return 0, ErrInvalidInput
		}
	}
	if n == 1 {
		return 0, nil
	}
	size := 1 << n
	dp := make([][]int, size)
	for mask := range dp {
		dp[mask] = make([]int, n)
		for city := range dp[mask] {
			dp[mask][city] = math.MaxInt
		}
	}
	dp[1][0] = 0
	for mask := 1; mask < size; mask++ {
		for last := 0; last < n; last++ {
			if dp[mask][last] == math.MaxInt || mask&(1<<last) == 0 {
				continue
			}
			for next := 0; next < n; next++ {
				if mask&(1<<next) != 0 {
					continue
				}
				nextMask := mask | (1 << next)
				if candidate := dp[mask][last] + costs[last][next]; candidate < dp[nextMask][next] {
					dp[nextMask][next] = candidate
				}
			}
		}
	}
	best := math.MaxInt
	for last := 1; last < n; last++ {
		if dp[size-1][last] != math.MaxInt {
			best = min(best, dp[size-1][last]+costs[last][0])
		}
	}
	if best == math.MaxInt {
		return 0, ErrInvalidInput
	}
	return best, nil
}
