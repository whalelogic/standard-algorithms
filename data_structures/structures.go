// Package data_structures contains reusable implementations of common data
// structures.
package data_structures

import (
	"cmp"
	"errors"
	"slices"
)

var (
	ErrEmpty = errors.New("data structure is empty")
	ErrIndex = errors.New("index out of range")
)

// LinkedList is a singly linked list.
type LinkedList[T any] struct {
	head *listNode[T]
	len  int
}

type listNode[T any] struct {
	value T
	next  *listNode[T]
}

// Append adds a value at the end of the list.
func (list *LinkedList[T]) Append(value T) {
	node := &listNode[T]{value: value}
	if list.head == nil {
		list.head = node
	} else {
		last := list.head
		for last.next != nil {
			last = last.next
		}
		last.next = node
	}
	list.len++
}

// Remove removes the first matching value.
func (list *LinkedList[T]) Remove(equal func(T) bool) bool {
	var previous *listNode[T]
	for node := list.head; node != nil; node = node.next {
		if !equal(node.value) {
			previous = node
			continue
		}
		if previous == nil {
			list.head = node.next
		} else {
			previous.next = node.next
		}
		list.len--
		return true
	}
	return false
}

// Values returns the list contents in order.
func (list *LinkedList[T]) Values() []T {
	values := make([]T, 0, list.len)
	for node := list.head; node != nil; node = node.next {
		values = append(values, node.value)
	}
	return values
}

// Len returns the number of list elements.
func (list *LinkedList[T]) Len() int { return list.len }

// Stack is a last-in-first-out collection.
type Stack[T any] struct{ values []T }

func (stack *Stack[T]) Push(value T) { stack.values = append(stack.values, value) }
func (stack *Stack[T]) Len() int     { return len(stack.values) }

// Pop removes and returns the top value.
func (stack *Stack[T]) Pop() (T, error) {
	if len(stack.values) == 0 {
		var zero T
		return zero, ErrEmpty
	}
	last := len(stack.values) - 1
	value := stack.values[last]
	stack.values[last] = *new(T)
	stack.values = stack.values[:last]
	return value, nil
}

// Queue is a first-in-first-out collection.
type Queue[T any] struct{ values []T }

func (queue *Queue[T]) Enqueue(value T) { queue.values = append(queue.values, value) }
func (queue *Queue[T]) Len() int        { return len(queue.values) }

// Dequeue removes and returns the oldest value.
func (queue *Queue[T]) Dequeue() (T, error) {
	if len(queue.values) == 0 {
		var zero T
		return zero, ErrEmpty
	}
	value := queue.values[0]
	queue.values[0] = *new(T)
	queue.values = queue.values[1:]
	return value, nil
}

// Deque is a double-ended queue.
type Deque[T any] struct{ values []T }

func (deque *Deque[T]) Len() int { return len(deque.values) }
func (deque *Deque[T]) PushFront(value T) {
	deque.values = append(deque.values, *new(T))
	copy(deque.values[1:], deque.values[:len(deque.values)-1])
	deque.values[0] = value
}
func (deque *Deque[T]) PushBack(value T)     { deque.values = append(deque.values, value) }
func (deque *Deque[T]) PopFront() (T, error) { return deque.popFront() }
func (deque *Deque[T]) PopBack() (T, error)  { return deque.popBack() }

func (deque *Deque[T]) popFront() (T, error) {
	if len(deque.values) == 0 {
		var zero T
		return zero, ErrEmpty
	}
	value := deque.values[0]
	copy(deque.values, deque.values[1:])
	var zero T
	deque.values[len(deque.values)-1] = zero
	deque.values = deque.values[:len(deque.values)-1]
	return value, nil
}

func (deque *Deque[T]) popBack() (T, error) {
	if len(deque.values) == 0 {
		var zero T
		return zero, ErrEmpty
	}
	last := len(deque.values) - 1
	value := deque.values[last]
	var zero T
	deque.values[last] = zero
	deque.values = deque.values[:last]
	return value, nil
}

// HashTable is a generic key/value hash table backed by Go's built-in map.
type HashTable[K comparable, V any] struct{ values map[K]V }

func (table *HashTable[K, V]) Set(key K, value V) {
	if table.values == nil {
		table.values = make(map[K]V)
	}
	table.values[key] = value
}
func (table *HashTable[K, V]) Get(key K) (V, bool) { value, ok := table.values[key]; return value, ok }
func (table *HashTable[K, V]) Delete(key K)        { delete(table.values, key) }
func (table *HashTable[K, V]) Len() int            { return len(table.values) }

// Heap is a binary min-heap or max-heap depending on its constructor.
type Heap[T cmp.Ordered] struct {
	values []T
	max    bool
}

// NewMinHeap constructs an empty min-heap.
func NewMinHeap[T cmp.Ordered]() *Heap[T] { return &Heap[T]{} }

// NewMaxHeap constructs an empty max-heap.
func NewMaxHeap[T cmp.Ordered]() *Heap[T] { return &Heap[T]{max: true} }

func (heap *Heap[T]) before(a, b T) bool {
	if heap.max {
		return a > b
	}
	return a < b
}

// Push adds a value to the heap.
func (heap *Heap[T]) Push(value T) {
	heap.values = append(heap.values, value)
	for child := len(heap.values) - 1; child > 0; {
		parent := (child - 1) / 2
		if !heap.before(heap.values[child], heap.values[parent]) {
			break
		}
		heap.values[child], heap.values[parent] = heap.values[parent], heap.values[child]
		child = parent
	}
}

// Pop removes and returns the highest-priority value.
func (heap *Heap[T]) Pop() (T, error) {
	if len(heap.values) == 0 {
		var zero T
		return zero, ErrEmpty
	}
	value := heap.values[0]
	last := len(heap.values) - 1
	heap.values[0] = heap.values[last]
	var zero T
	heap.values[last] = zero
	heap.values = heap.values[:last]
	for parent := 0; parent < len(heap.values); {
		child := parent*2 + 1
		if child >= len(heap.values) {
			break
		}
		if child+1 < len(heap.values) && heap.before(heap.values[child+1], heap.values[child]) {
			child++
		}
		if !heap.before(heap.values[child], heap.values[parent]) {
			break
		}
		heap.values[parent], heap.values[child] = heap.values[child], heap.values[parent]
		parent = child
	}
	return value, nil
}

func (heap *Heap[T]) Len() int { return len(heap.values) }

// AdjacencyList is an undirected graph represented by neighbor lists.
type AdjacencyList struct{ edges map[int][]int }

func NewAdjacencyList() *AdjacencyList { return &AdjacencyList{edges: make(map[int][]int)} }

// AddEdge adds an undirected edge between two vertices.
func (graph *AdjacencyList) AddEdge(from, to int) {
	if graph.edges == nil {
		graph.edges = make(map[int][]int)
	}
	graph.edges[from] = append(graph.edges[from], to)
	graph.edges[to] = append(graph.edges[to], from)
}

// Neighbors returns a copy of the neighbors of vertex.
func (graph *AdjacencyList) Neighbors(vertex int) []int {
	return slices.Clone(graph.edges[vertex])
}

// AdjacencyMatrix is an undirected graph represented by a boolean matrix.
type AdjacencyMatrix struct{ edges [][]bool }

func NewAdjacencyMatrix(vertices int) (*AdjacencyMatrix, error) {
	if vertices < 0 {
		return nil, ErrIndex
	}
	matrix := &AdjacencyMatrix{edges: make([][]bool, vertices)}
	for i := range matrix.edges {
		matrix.edges[i] = make([]bool, vertices)
	}
	return matrix, nil
}

func (graph *AdjacencyMatrix) AddEdge(from, to int) error {
	if from < 0 || from >= len(graph.edges) || to < 0 || to >= len(graph.edges) {
		return ErrIndex
	}
	graph.edges[from][to], graph.edges[to][from] = true, true
	return nil
}

func (graph *AdjacencyMatrix) HasEdge(from, to int) (bool, error) {
	if from < 0 || from >= len(graph.edges) || to < 0 || to >= len(graph.edges) {
		return false, ErrIndex
	}
	return graph.edges[from][to], nil
}

// DisjointSet is a union-find structure with path compression and union by rank.
type DisjointSet struct {
	parent []int
	rank   []int
}

func NewDisjointSet(size int) (*DisjointSet, error) {
	if size < 0 {
		return nil, ErrIndex
	}
	set := &DisjointSet{parent: make([]int, size), rank: make([]int, size)}
	for i := range set.parent {
		set.parent[i] = i
	}
	return set, nil
}

func (set *DisjointSet) Find(value int) (int, error) {
	if value < 0 || value >= len(set.parent) {
		return 0, ErrIndex
	}
	if set.parent[value] != value {
		set.parent[value], _ = set.Find(set.parent[value])
	}
	return set.parent[value], nil
}

func (set *DisjointSet) Union(left, right int) error {
	leftRoot, err := set.Find(left)
	if err != nil {
		return err
	}
	rightRoot, err := set.Find(right)
	if err != nil {
		return err
	}
	if leftRoot == rightRoot {
		return nil
	}
	if set.rank[leftRoot] < set.rank[rightRoot] {
		set.parent[leftRoot] = rightRoot
	} else if set.rank[leftRoot] > set.rank[rightRoot] {
		set.parent[rightRoot] = leftRoot
	} else {
		set.parent[rightRoot] = leftRoot
		set.rank[leftRoot]++
	}
	return nil
}

// Trie stores words as Unicode runes.
type Trie struct{ root trieNode }

type trieNode struct {
	children map[rune]*trieNode
	word     bool
}

func (trie *Trie) Insert(word string) {
	node := &trie.root
	for _, character := range word {
		if node.children == nil {
			node.children = make(map[rune]*trieNode)
		}
		if node.children[character] == nil {
			node.children[character] = &trieNode{}
		}
		node = node.children[character]
	}
	node.word = true
}

func (trie *Trie) Contains(word string) bool {
	node := &trie.root
	for _, character := range word {
		node = node.children[character]
		if node == nil {
			return false
		}
	}
	return node.word
}

func (trie *Trie) HasPrefix(prefix string) bool {
	node := &trie.root
	for _, character := range prefix {
		node = node.children[character]
		if node == nil {
			return false
		}
	}
	return true
}
