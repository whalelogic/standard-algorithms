# Go Algorithms

Reusable Go implementations of common algorithms and data structures. Import
the package you need from `github.com/whalelogic/goalgo`; the root `main.go` and
other example programs can still be run locally.

```go
import (
    "github.com/whalelogic/goalgo/search"
    algosort "github.com/whalelogic/goalgo/sort"
)

values := algosort.MergeSort([]int{5, 2, 4, 1})
index := search.BinarySearch(values, 4)
```

## Packages

- `sort`: Bubble, Quick, Merge, Insertion, Selection, Heap, Radix, Counting,
  Shell, and Bucket sort.
- `search`: Linear and Binary search; DFS, BFS, A*, Dijkstra, Bellman-Ford,
  and Floyd-Warshall; generic binary search tree.
- `data_structures`: Linked list, stack, queue, deque, hash table, binary,
  AVL, red-black and B-trees, trie, adjacency-list and adjacency-matrix
  graphs, min/max heaps, and disjoint set (union-find).
- `dynamic_programming`: Fibonacci, 0/1 Knapsack, Longest Common Subsequence,
  Coin Change, Matrix Chain Multiplication, Edit Distance, Rod Cutting,
  Partition, and Traveling Salesman.
- `greedy`: Activity Selection, Huffman Coding, Kruskal, Prim, Job Scheduling,
  and Fractional Knapsack.
- `data_structures/arrays`: Generic reverse and countdown iterators.
- `filters`: In-place and copying string filters.
- `sequence`: Generic slice iterator.
- `parse`: Character and rune counting and buffered input helpers.
- `random`, `bruteforce`, and `util`: PIN helpers and slice utilities.

In-place sorts mutate their input; `MergeSort` and `QuickSort` return a sorted
slice without requiring mutation of the original. Algorithms that can reject
unsupported input return an error. Empty stack, queue, deque, and heap removals
return `ErrEmpty`.

Run the examples and check all packages with:

```sh
go run .
go test ./...
```
