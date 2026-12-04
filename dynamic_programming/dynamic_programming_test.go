package dynamic_programming

import "testing"

func TestDynamicProgrammingExamples(t *testing.T) {
	fib, err := Fibonacci(10)
	if err != nil || fib != 55 {
		t.Fatalf("Fibonacci(10) = %d, %v", fib, err)
	}
	knapsack, err := Knapsack([]int{2, 3, 4}, []int{4, 5, 6}, 5)
	if err != nil || knapsack != 9 {
		t.Fatalf("Knapsack() = %d, %v", knapsack, err)
	}
	if got := LongestCommonSubsequence("ABCBDAB", "BDCABA"); got != 4 {
		t.Fatalf("LongestCommonSubsequence() = %d", got)
	}
	coins, possible, err := MinCoins([]int{1, 3, 4}, 6)
	if err != nil || !possible || coins != 2 {
		t.Fatalf("MinCoins() = %d, %t, %v", coins, possible, err)
	}
	chain, err := MatrixChainMultiplication([]int{40, 20, 30, 10, 30})
	if err != nil || chain != 26000 {
		t.Fatalf("MatrixChainMultiplication() = %d, %v", chain, err)
	}
	if got := EditDistance("kitten", "sitting"); got != 3 {
		t.Fatalf("EditDistance() = %d", got)
	}
	rod, err := RodCutting([]int{1, 5, 8, 9}, 4)
	if err != nil || rod != 10 {
		t.Fatalf("RodCutting() = %d, %v", rod, err)
	}
	partition, err := CanPartition([]int{1, 5, 11, 5})
	if err != nil || !partition {
		t.Fatalf("CanPartition() = %t, %v", partition, err)
	}
	tour, err := TravelingSalesman([][]int{{0, 10, 15, 20}, {10, 0, 35, 25}, {15, 35, 0, 30}, {20, 25, 30, 0}})
	if err != nil || tour != 80 {
		t.Fatalf("TravelingSalesman() = %d, %v", tour, err)
	}
}
