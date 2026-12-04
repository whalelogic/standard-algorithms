// Package greedy provides classic greedy algorithms.
package greedy

import (
	"errors"
	"math"
	"sort"
)

var ErrInvalidInput = errors.New("invalid input")

// Activity describes a task with a start and end time.
type Activity struct {
	Start int
	End   int
}

// ActivitySelection returns a maximum-size set of non-overlapping activities.
func ActivitySelection(activities []Activity) ([]Activity, error) {
	ordered := append([]Activity(nil), activities...)
	for _, activity := range ordered {
		if activity.End < activity.Start {
			return nil, ErrInvalidInput
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].End < ordered[j].End
	})
	selected := make([]Activity, 0, len(ordered))
	for _, activity := range ordered {
		if len(selected) == 0 || activity.Start >= selected[len(selected)-1].End {
			selected = append(selected, activity)
		}
	}
	return selected, nil
}

type huffmanNode struct {
	character rune
	frequency int
	order     int
	left      *huffmanNode
	right     *huffmanNode
}

// HuffmanCoding builds a rune-to-bit-string table from positive frequencies.
func HuffmanCoding(frequencies map[rune]int) (map[rune]string, error) {
	result := make(map[rune]string, len(frequencies))
	keys := make([]rune, 0, len(frequencies))
	for character, frequency := range frequencies {
		if frequency <= 0 {
			return nil, ErrInvalidInput
		}
		keys = append(keys, character)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	nodes := make([]*huffmanNode, 0, len(keys))
	for i, character := range keys {
		nodes = append(nodes, &huffmanNode{character: character, frequency: frequencies[character], order: i})
	}
	order := len(keys)
	for len(nodes) > 1 {
		sort.Slice(nodes, func(i, j int) bool {
			if nodes[i].frequency == nodes[j].frequency {
				return nodes[i].order < nodes[j].order
			}
			return nodes[i].frequency < nodes[j].frequency
		})
		left, right := nodes[0], nodes[1]
		nodes = append(nodes[2:], &huffmanNode{
			frequency: left.frequency + right.frequency,
			order:     order,
			left:      left,
			right:     right,
		})
		order++
	}
	var visit func(*huffmanNode, string)
	visit = func(node *huffmanNode, code string) {
		if node.left == nil && node.right == nil {
			if code == "" {
				code = "0"
			}
			result[node.character] = code
			return
		}
		visit(node.left, code+"0")
		visit(node.right, code+"1")
	}
	if len(nodes) > 0 {
		visit(nodes[0], "")
	}
	return result, nil
}

// Edge is a weighted undirected graph edge.
type Edge struct {
	From   int
	To     int
	Weight int
}

// Kruskal returns a minimum spanning forest and its total weight.
func Kruskal(vertices int, edges []Edge) ([]Edge, int, error) {
	if vertices < 0 {
		return nil, 0, ErrInvalidInput
	}
	ordered := append([]Edge(nil), edges...)
	for _, edge := range ordered {
		if edge.From < 0 || edge.From >= vertices || edge.To < 0 || edge.To >= vertices {
			return nil, 0, ErrInvalidInput
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Weight < ordered[j].Weight })
	parent, rank := make([]int, vertices), make([]int, vertices)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(value int) int {
		if parent[value] != value {
			parent[value] = find(parent[value])
		}
		return parent[value]
	}
	selected := make([]Edge, 0, max(0, vertices-1))
	total := 0
	for _, edge := range ordered {
		left, right := find(edge.From), find(edge.To)
		if left == right {
			continue
		}
		selected = append(selected, edge)
		total += edge.Weight
		if rank[left] < rank[right] {
			parent[left] = right
		} else if rank[left] > rank[right] {
			parent[right] = left
		} else {
			parent[right] = left
			rank[left]++
		}
	}
	return selected, total, nil
}

// Prim returns a minimum spanning forest and its total weight.
func Prim(vertices int, edges []Edge) ([]Edge, int, error) {
	if vertices < 0 {
		return nil, 0, ErrInvalidInput
	}
	adjacency := make([][]Edge, vertices)
	for _, edge := range edges {
		if edge.From < 0 || edge.From >= vertices || edge.To < 0 || edge.To >= vertices {
			return nil, 0, ErrInvalidInput
		}
		adjacency[edge.From] = append(adjacency[edge.From], edge)
		adjacency[edge.To] = append(adjacency[edge.To], Edge{From: edge.To, To: edge.From, Weight: edge.Weight})
	}
	visited := make([]bool, vertices)
	selected := make([]Edge, 0, max(0, vertices-1))
	total := 0
	for start := 0; start < vertices; start++ {
		if visited[start] {
			continue
		}
		visited[start] = true
		for {
			best, found := Edge{Weight: math.MaxInt}, false
			for from := range adjacency {
				if !visited[from] {
					continue
				}
				for _, edge := range adjacency[from] {
					if !visited[edge.To] && (!found || edge.Weight < best.Weight) {
						best, found = edge, true
					}
				}
			}
			if !found {
				break
			}
			visited[best.To] = true
			selected = append(selected, best)
			total += best.Weight
		}
	}
	return selected, total, nil
}

// Job represents a unit-duration task with a deadline and profit.
type Job struct {
	ID       string
	Deadline int
	Profit   int
}

// JobScheduling returns jobs placed in time slots and their total profit.
func JobScheduling(jobs []Job) ([]Job, int, error) {
	ordered := append([]Job(nil), jobs...)
	maxDeadline := 0
	for _, job := range ordered {
		if job.Deadline < 0 {
			return nil, 0, ErrInvalidInput
		}
		maxDeadline = max(maxDeadline, job.Deadline)
	}
	maxDeadline = min(maxDeadline, len(ordered))
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Profit > ordered[j].Profit })
	slots := make([]*Job, maxDeadline)
	total := 0
	for i := range ordered {
		if ordered[i].Profit <= 0 {
			continue
		}
		for slot := min(ordered[i].Deadline, maxDeadline) - 1; slot >= 0; slot-- {
			if slots[slot] == nil {
				slots[slot] = &ordered[i]
				total += ordered[i].Profit
				break
			}
		}
	}
	scheduled := make([]Job, 0)
	for _, job := range slots {
		if job != nil {
			scheduled = append(scheduled, *job)
		}
	}
	return scheduled, total, nil
}

// Item describes an item that can be divided fractionally.
type Item struct {
	Weight float64
	Value  float64
}

// FractionalKnapsack returns the maximum value that fits within capacity.
func FractionalKnapsack(items []Item, capacity float64) (float64, error) {
	if capacity < 0 {
		return 0, ErrInvalidInput
	}
	ordered := append([]Item(nil), items...)
	for _, item := range ordered {
		if item.Weight <= 0 || item.Value < 0 {
			return 0, ErrInvalidInput
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Value/ordered[i].Weight > ordered[j].Value/ordered[j].Weight
	})
	total := 0.0
	for _, item := range ordered {
		if capacity <= 0 {
			break
		}
		weight := math.Min(capacity, item.Weight)
		total += item.Value * weight / item.Weight
		capacity -= weight
	}
	return total, nil
}
