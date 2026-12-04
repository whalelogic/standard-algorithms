package data_structures

import (
	"cmp"
	"errors"
)

var ErrInvalidDegree = errors.New("B-tree minimum degree must be at least two")

// AVLTree is a self-balancing binary search tree.
type AVLTree[T cmp.Ordered] struct{ root *avlNode[T] }

type avlNode[T cmp.Ordered] struct {
	value       T
	height      int
	left, right *avlNode[T]
}

func avlHeight[T cmp.Ordered](node *avlNode[T]) int {
	if node == nil {
		return 0
	}
	return node.height
}

func updateAVLHeight[T cmp.Ordered](node *avlNode[T]) {
	node.height = 1 + max(avlHeight(node.left), avlHeight(node.right))
}

func rotateAVLRight[T cmp.Ordered](root *avlNode[T]) *avlNode[T] {
	pivot := root.left
	root.left = pivot.right
	pivot.right = root
	updateAVLHeight(root)
	updateAVLHeight(pivot)
	return pivot
}

func rotateAVLLeft[T cmp.Ordered](root *avlNode[T]) *avlNode[T] {
	pivot := root.right
	root.right = pivot.left
	pivot.left = root
	updateAVLHeight(root)
	updateAVLHeight(pivot)
	return pivot
}

func insertAVL[T cmp.Ordered](root *avlNode[T], value T) *avlNode[T] {
	if root == nil {
		return &avlNode[T]{value: value, height: 1}
	}
	if value < root.value {
		root.left = insertAVL(root.left, value)
	} else if value > root.value {
		root.right = insertAVL(root.right, value)
	} else {
		return root
	}
	updateAVLHeight(root)
	balance := avlHeight(root.left) - avlHeight(root.right)
	if balance > 1 {
		if value > root.left.value {
			root.left = rotateAVLLeft(root.left)
		}
		return rotateAVLRight(root)
	}
	if balance < -1 {
		if value < root.right.value {
			root.right = rotateAVLRight(root.right)
		}
		return rotateAVLLeft(root)
	}
	return root
}

func (tree *AVLTree[T]) Insert(value T) { tree.root = insertAVL(tree.root, value) }

func (tree *AVLTree[T]) Contains(value T) bool {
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

func (tree *AVLTree[T]) InOrder() []T {
	values := []T{}
	var visit func(*avlNode[T])
	visit = func(node *avlNode[T]) {
		if node != nil {
			visit(node.left)
			values = append(values, node.value)
			visit(node.right)
		}
	}
	visit(tree.root)
	return values
}

type redBlackNode[T cmp.Ordered] struct {
	value       T
	red         bool
	left, right *redBlackNode[T]
	parent      *redBlackNode[T]
}

// RedBlackTree is a balanced binary search tree.
type RedBlackTree[T cmp.Ordered] struct{ root *redBlackNode[T] }

func (tree *RedBlackTree[T]) rotateLeft(node *redBlackNode[T]) {
	pivot := node.right
	node.right = pivot.left
	if pivot.left != nil {
		pivot.left.parent = node
	}
	pivot.parent = node.parent
	if node.parent == nil {
		tree.root = pivot
	} else if node == node.parent.left {
		node.parent.left = pivot
	} else {
		node.parent.right = pivot
	}
	pivot.left = node
	node.parent = pivot
}

func (tree *RedBlackTree[T]) rotateRight(node *redBlackNode[T]) {
	pivot := node.left
	node.left = pivot.right
	if pivot.right != nil {
		pivot.right.parent = node
	}
	pivot.parent = node.parent
	if node.parent == nil {
		tree.root = pivot
	} else if node == node.parent.right {
		node.parent.right = pivot
	} else {
		node.parent.left = pivot
	}
	pivot.right = node
	node.parent = pivot
}

func (tree *RedBlackTree[T]) Insert(value T) {
	var parent *redBlackNode[T]
	current := tree.root
	for current != nil {
		parent = current
		if value == current.value {
			return
		}
		if value < current.value {
			current = current.left
		} else {
			current = current.right
		}
	}
	node := &redBlackNode[T]{value: value, red: true, parent: parent}
	if parent == nil {
		tree.root = node
	} else if value < parent.value {
		parent.left = node
	} else {
		parent.right = node
	}
	for node != tree.root && node.parent.red {
		if node.parent == node.parent.parent.left {
			uncle := node.parent.parent.right
			if uncle != nil && uncle.red {
				node.parent.red = false
				uncle.red = false
				node.parent.parent.red = true
				node = node.parent.parent
			} else {
				if node == node.parent.right {
					node = node.parent
					tree.rotateLeft(node)
				}
				node.parent.red = false
				node.parent.parent.red = true
				tree.rotateRight(node.parent.parent)
			}
		} else {
			uncle := node.parent.parent.left
			if uncle != nil && uncle.red {
				node.parent.red = false
				uncle.red = false
				node.parent.parent.red = true
				node = node.parent.parent
			} else {
				if node == node.parent.left {
					node = node.parent
					tree.rotateRight(node)
				}
				node.parent.red = false
				node.parent.parent.red = true
				tree.rotateLeft(node.parent.parent)
			}
		}
	}
	tree.root.red = false
}

func (tree *RedBlackTree[T]) Contains(value T) bool {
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

func (tree *RedBlackTree[T]) InOrder() []T {
	values := []T{}
	var visit func(*redBlackNode[T])
	visit = func(node *redBlackNode[T]) {
		if node != nil {
			visit(node.left)
			values = append(values, node.value)
			visit(node.right)
		}
	}
	visit(tree.root)
	return values
}

type bTreeNode[T cmp.Ordered] struct {
	keys     []T
	children []*bTreeNode[T]
	leaf     bool
}

// BTree is a B-tree whose degree is the minimum number of children of every
// non-root internal node.
type BTree[T cmp.Ordered] struct {
	root      *bTreeNode[T]
	minDegree int
}

func NewBTree[T cmp.Ordered](minimumDegree int) (*BTree[T], error) {
	if minimumDegree < 2 {
		return nil, ErrInvalidDegree
	}
	return &BTree[T]{root: &bTreeNode[T]{leaf: true}, minDegree: minimumDegree}, nil
}

func (tree *BTree[T]) Contains(value T) bool {
	node := tree.root
	for node != nil {
		i := 0
		for i < len(node.keys) && value > node.keys[i] {
			i++
		}
		if i < len(node.keys) && value == node.keys[i] {
			return true
		}
		if node.leaf {
			return false
		}
		node = node.children[i]
	}
	return false
}

func (tree *BTree[T]) Insert(value T) {
	if tree.Contains(value) {
		return
	}
	maximumKeys := 2*tree.minDegree - 1
	if len(tree.root.keys) == maximumKeys {
		root := &bTreeNode[T]{leaf: false, children: []*bTreeNode[T]{tree.root}}
		tree.splitChild(root, 0)
		tree.root = root
	}
	tree.insertNonFull(tree.root, value)
}

func (tree *BTree[T]) splitChild(parent *bTreeNode[T], index int) {
	degree := tree.minDegree
	full := parent.children[index]
	right := &bTreeNode[T]{leaf: full.leaf}
	middle := full.keys[degree-1]
	right.keys = append(right.keys, full.keys[degree:]...)
	full.keys = full.keys[:degree-1]
	if !full.leaf {
		right.children = append(right.children, full.children[degree:]...)
		full.children = full.children[:degree]
	}
	parent.children = append(parent.children, nil)
	copy(parent.children[index+2:], parent.children[index+1:])
	parent.children[index+1] = right
	parent.keys = append(parent.keys, middle)
	copy(parent.keys[index+1:], parent.keys[index:])
	parent.keys[index] = middle
}

func (tree *BTree[T]) insertNonFull(node *bTreeNode[T], value T) {
	index := len(node.keys) - 1
	if node.leaf {
		node.keys = append(node.keys, value)
		for index >= 0 && value < node.keys[index] {
			node.keys[index+1] = node.keys[index]
			index--
		}
		node.keys[index+1] = value
		return
	}
	for index >= 0 && value < node.keys[index] {
		index--
	}
	index++
	if len(node.children[index].keys) == 2*tree.minDegree-1 {
		tree.splitChild(node, index)
		if value > node.keys[index] {
			index++
		}
	}
	tree.insertNonFull(node.children[index], value)
}

func (tree *BTree[T]) InOrder() []T {
	values := []T{}
	var visit func(*bTreeNode[T])
	visit = func(node *bTreeNode[T]) {
		if node == nil {
			return
		}
		for i, key := range node.keys {
			if !node.leaf {
				visit(node.children[i])
			}
			values = append(values, key)
		}
		if !node.leaf {
			visit(node.children[len(node.keys)])
		}
	}
	visit(tree.root)
	return values
}
