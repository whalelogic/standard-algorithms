package data_structures

import (
	"slices"
	"testing"
)

func TestTreesMaintainOrderedValues(t *testing.T) {
	input := []int{8, 3, 10, 1, 6, 14, 4, 7, 13, 2, 5, 9, 12, 11}
	want := slices.Clone(input)
	slices.Sort(want)

	var avl AVLTree[int]
	var redBlack RedBlackTree[int]
	tree, err := NewBTree[int](2)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range input {
		avl.Insert(value)
		redBlack.Insert(value)
		tree.Insert(value)
	}
	for name, values := range map[string][]int{
		"AVL":       avl.InOrder(),
		"red-black": redBlack.InOrder(),
		"B-tree":    tree.InOrder(),
	} {
		if !slices.Equal(values, want) {
			t.Errorf("%s in-order = %v, want %v", name, values, want)
		}
	}
	for _, value := range input {
		if !avl.Contains(value) || !redBlack.Contains(value) || !tree.Contains(value) {
			t.Errorf("a tree failed to find %d", value)
		}
	}
}

func TestContainers(t *testing.T) {
	var deque Deque[int]
	deque.PushFront(2)
	deque.PushFront(1)
	deque.PushBack(3)
	if got, err := deque.PopFront(); err != nil || got != 1 {
		t.Fatalf("PopFront() = %d, %v; want 1", got, err)
	}
	if got, err := deque.PopBack(); err != nil || got != 3 {
		t.Fatalf("PopBack() = %d, %v; want 3", got, err)
	}
	minHeap := NewMinHeap[int]()
	for _, value := range []int{4, 1, 3, 2} {
		minHeap.Push(value)
	}
	for want := 1; want <= 4; want++ {
		got, err := minHeap.Pop()
		if err != nil || got != want {
			t.Fatalf("heap Pop() = %d, %v; want %d", got, err, want)
		}
	}
}
