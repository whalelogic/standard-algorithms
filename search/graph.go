package search

import (
	"errors"
	"math"
)

// WeightedEdge represents a directed edge to To with the given Weight.
type WeightedEdge struct {
	To     int
	Weight int
}

// WeightedGraph maps vertices to their outgoing weighted edges.
type WeightedGraph map[int][]WeightedEdge

// BreadthFirstSearch returns vertices reachable from start in breadth-first order.
func BreadthFirstSearch(graph map[int][]int, start int) []int {
	order := []int{}
	seen := map[int]bool{start: true}
	queue := []int{start}
	for len(queue) > 0 {
		vertex := queue[0]
		queue = queue[1:]
		order = append(order, vertex)
		for _, neighbor := range graph[vertex] {
			if !seen[neighbor] {
				seen[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	return order
}

// DepthFirstSearch returns vertices reachable from start in depth-first order.
func DepthFirstSearch(graph map[int][]int, start int) []int {
	order := []int{}
	seen := make(map[int]bool)
	stack := []int{start}
	for len(stack) > 0 {
		last := len(stack) - 1
		vertex := stack[last]
		stack = stack[:last]
		if seen[vertex] {
			continue
		}
		seen[vertex] = true
		order = append(order, vertex)
		for i := len(graph[vertex]) - 1; i >= 0; i-- {
			if !seen[graph[vertex][i]] {
				stack = append(stack, graph[vertex][i])
			}
		}
	}
	return order
}

var (
	ErrNegativeEdge    = errors.New("algorithm requires non-negative edge weights")
	ErrNegativeCycle   = errors.New("graph contains a negative-weight cycle")
	ErrNonSquareMatrix = errors.New("distance matrix must be square")
)

// Dijkstra returns shortest distances from source. Unreachable vertices are
// omitted from the result.
func Dijkstra(graph WeightedGraph, source int) (map[int]int, error) {
	distances := map[int]int{source: 0}
	visited := make(map[int]bool)
	for {
		vertex, distance, found := closestUnvisited(distances, visited)
		if !found {
			break
		}
		visited[vertex] = true
		for _, edge := range graph[vertex] {
			if edge.Weight < 0 {
				return nil, ErrNegativeEdge
			}
			if candidate, ok := addInt(distance, edge.Weight); ok {
				old, exists := distances[edge.To]
				if !exists || candidate < old {
					distances[edge.To] = candidate
				}
			}
		}
	}
	return distances, nil
}

// BellmanFord returns shortest distances from source and rejects negative cycles.
func BellmanFord(graph WeightedGraph, source int) (map[int]int, error) {
	distances := map[int]int{source: 0}
	edges := make([]struct {
		from int
		edge WeightedEdge
	}, 0)
	vertices := map[int]struct{}{source: {}}
	for from, outgoing := range graph {
		vertices[from] = struct{}{}
		for _, edge := range outgoing {
			vertices[edge.To] = struct{}{}
			edges = append(edges, struct {
				from int
				edge WeightedEdge
			}{from, edge})
		}
	}
	vertices[source] = struct{}{}
	for i := 0; i < len(vertices)-1; i++ {
		changed := false
		for _, item := range edges {
			distance, reachable := distances[item.from]
			if !reachable {
				continue
			}
			candidate, ok := addInt(distance, item.edge.Weight)
			if !ok {
				continue
			}
			old, exists := distances[item.edge.To]
			if !exists || candidate < old {
				distances[item.edge.To] = candidate
				changed = true
			}
		}
		if !changed {
			return distances, nil
		}
	}
	for _, item := range edges {
		distance, reachable := distances[item.from]
		if !reachable {
			continue
		}
		candidate, ok := addInt(distance, item.edge.Weight)
		if ok {
			if old, exists := distances[item.edge.To]; !exists || candidate < old {
				return nil, ErrNegativeCycle
			}
		}
	}
	return distances, nil
}

// FloydWarshall computes all-pairs shortest paths. The value inf is preserved
// for unreachable pairs and the input matrix is not modified.
func FloydWarshall(distances [][]int, inf int) ([][]int, error) {
	n := len(distances)
	result := make([][]int, n)
	for i, row := range distances {
		if len(row) != n {
			return nil, ErrNonSquareMatrix
		}
		result[i] = append([]int(nil), row...)
	}
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if result[i][k] == inf {
				continue
			}
			for j := 0; j < n; j++ {
				if result[k][j] == inf {
					continue
				}
				candidate, ok := addInt(result[i][k], result[k][j])
				if ok && candidate < result[i][j] {
					result[i][j] = candidate
				}
			}
		}
	}
	return result, nil
}

// AStar finds a shortest path using a non-negative heuristic. It returns false
// when goal cannot be reached.
func AStar(graph WeightedGraph, start, goal int, heuristic func(int) int) ([]int, int, bool) {
	if heuristic == nil || heuristic(start) < 0 || heuristic(goal) < 0 {
		return nil, 0, false
	}
	gScore := map[int]int{start: 0}
	parent := make(map[int]int)
	open := []int{start}
	closed := make(map[int]bool)
	for len(open) > 0 {
		best := 0
		for i := 1; i < len(open); i++ {
			if gScore[open[i]]+heuristic(open[i]) < gScore[open[best]]+heuristic(open[best]) {
				best = i
			}
		}
		current := open[best]
		open = append(open[:best], open[best+1:]...)
		if current == goal {
			path := []int{goal}
			for path[len(path)-1] != start {
				path = append(path, parent[path[len(path)-1]])
			}
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path, gScore[goal], true
		}
		closed[current] = true
		for _, edge := range graph[current] {
			if edge.Weight < 0 || heuristic(edge.To) < 0 {
				return nil, 0, false
			}
			candidate, ok := addInt(gScore[current], edge.Weight)
			if !ok {
				continue
			}
			old, exists := gScore[edge.To]
			if exists && candidate >= old {
				continue
			}
			parent[edge.To] = current
			gScore[edge.To] = candidate
			if closed[edge.To] {
				delete(closed, edge.To)
			}
			if !contains(open, edge.To) {
				open = append(open, edge.To)
			}
		}
	}
	return nil, 0, false
}

func closestUnvisited(distances map[int]int, visited map[int]bool) (int, int, bool) {
	vertex, distance, found := 0, 0, false
	for candidate, value := range distances {
		if !visited[candidate] && (!found || value < distance) {
			vertex, distance, found = candidate, value, true
		}
	}
	return vertex, distance, found
}

func contains(values []int, target int) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func addInt(left, right int) (int, bool) {
	if right > 0 && left > math.MaxInt-right {
		return 0, false
	}
	if right < 0 && left < math.MinInt-right {
		return 0, false
	}
	return left + right, true
}
