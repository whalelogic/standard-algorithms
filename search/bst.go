package search

import "cmp"

// BinarySearchTree is an unbalanced binary search tree.
type BinarySearchTree[T cmp.Ordered] struct {
	root *treeNode[T]
}

type treeNode[T cmp.Ordered] struct {
	value       T
	left, right *treeNode[T]
}

// Insert adds value to the tree. Duplicate values are ignored.
func (tree *BinarySearchTree[T]) Insert(value T) {
	if tree.root == nil {
		tree.root = &treeNode[T]{value: value}
		return
	}
	node := tree.root
	for {
		if value == node.value {
			return
		}
		if value < node.value {
			if node.left == nil {
				node.left = &treeNode[T]{value: value}
				return
			}
			node = node.left
		} else {
			if node.right == nil {
				node.right = &treeNode[T]{value: value}
				return
			}
			node = node.right
		}
	}
}

// Contains reports whether value is in the tree.
func (tree *BinarySearchTree[T]) Contains(value T) bool {
	for node := tree.root; node != nil; {
		if value == node.value {
			return true
		}
		if value < node.value {
			node = node.left
		} else {
			node = node.right
		}
	}
	return false
}

// InOrder returns the values in ascending order.
func (tree *BinarySearchTree[T]) InOrder() []T {
	values := []T{}
	var visit func(*treeNode[T])
	visit = func(node *treeNode[T]) {
		if node == nil {
			return
		}
		visit(node.left)
		values = append(values, node.value)
		visit(node.right)
	}
	visit(tree.root)
	return values
}
